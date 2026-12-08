package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"api/internal/core/domain"
	"api/internal/core/port"
)

// Sign-in history (M15 C4): which flows record which access events, and that recording never changes their answer

const (
	accessPassword = "Secreta-123!"
	accessIP       = "203.0.113.7"
	accessAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/131.0"
)

var accessMeta = domain.RequestMeta{IP: accessIP, UserAgent: accessAgent}

// accessRepo adds to fakeRepo what the password, TOTP and sign-out flows touch
type accessRepo struct {
	*fakeRepo
	mu        sync.Mutex
	failures  map[string]int
	lockedAt  map[string]time.Time
	secret    []byte
	challenge *domain.Challenge
	attempts  int
	sessionOf map[string]domain.Session // by token hash
	revoked   []string
	roles     []domain.RoleAssignment
}

func (r *accessRepo) Roles(context.Context, string) ([]domain.RoleAssignment, error) {
	return r.roles, nil
}

func newAccessRepo() *accessRepo {
	return &accessRepo{fakeRepo: newFakeRepo(), failures: map[string]int{}, lockedAt: map[string]time.Time{}, sessionOf: map[string]domain.Session{}}
}

func (r *accessRepo) RecordFailedSignIn(_ context.Context, userID string, max int, lockFor time.Duration) (port.FailedSignIn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failures[userID]++
	out := port.FailedSignIn{Attempts: r.failures[userID]}
	if out.Attempts >= max {
		until := time.Now().Add(lockFor)
		_, already := r.lockedAt[userID]
		r.lockedAt[userID] = until
		out.LockedUntil, out.LockedNow = &until, !already
	}
	return out, nil
}

func (r *accessRepo) CompleteSignIn(ctx context.Context, s port.NewSession) (string, error) {
	_, _ = r.fakeRepo.CompleteSignIn(ctx, s)
	id := "sess-" + s.UserID
	r.sessionOf[string(s.TokenHash)] = domain.Session{ID: id, UserID: s.UserID, MFAMethod: s.MFAMethod, LastSeenAt: time.Now(), ExpiresAt: s.ExpiresAt}
	return id, nil
}

func (r *accessRepo) TOTP(_ context.Context, userID string) (domain.TOTPFactor, error) {
	if !r.totp[userID] {
		return domain.TOTPFactor{}, domain.ErrNotFound
	}
	now := time.Now()
	return domain.TOTPFactor{ID: "f-" + userID, UserID: userID, SecretCiphertext: r.secret, ConfirmedAt: &now}, nil
}

func (r *accessRepo) CreateChallenge(_ context.Context, c domain.Challenge) (string, error) {
	c.ID = "ch"
	r.challenge, r.attempts = &c, 0
	return c.ID, nil
}

func (r *accessRepo) OpenChallenge(_ context.Context, tokenHash []byte, purpose string) (domain.Challenge, error) {
	if r.challenge == nil || !bytes.Equal(r.challenge.TokenHash, tokenHash) || r.challenge.Purpose != purpose {
		return domain.Challenge{}, domain.ErrNotFound
	}
	return *r.challenge, nil
}

func (r *accessRepo) CountAttempt(context.Context, string) (int, error) {
	r.attempts++
	return r.attempts, nil
}
func (r *accessRepo) ConsumeChallenge(context.Context, string) (bool, error) {
	ok := r.challenge != nil
	r.challenge = nil
	return ok, nil
}
func (r *accessRepo) UseTOTPStep(context.Context, string, int64) (bool, error) { return true, nil }

func (r *accessRepo) SessionByToken(_ context.Context, tokenHash []byte) (domain.Session, error) {
	s, ok := r.sessionOf[string(tokenHash)]
	if !ok {
		return domain.Session{}, domain.ErrNotFound
	}
	return s, nil
}

func (r *accessRepo) TouchSession(context.Context, string) error { return nil }

func (r *accessRepo) RevokeSession(_ context.Context, id string) error {
	r.revoked = append(r.revoked, id)
	for k, s := range r.sessionOf {
		if s.ID == id {
			delete(r.sessionOf, k)
		}
	}
	return nil
}

// recorder keeps the access events in memory (port.AccessRecorder)
type recorder struct {
	mu     sync.Mutex
	events []domain.AccessEvent
}

func (r *recorder) RecordAccess(_ context.Context, e domain.AccessEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *recorder) actions() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.events))
	for i, e := range r.events {
		out[i] = e.Action
	}
	return out
}

type okCaptcha struct{}

func (okCaptcha) Verify(context.Context, string, string) error { return nil }

// plainBox "decrypts" to the stored bytes, so the test knows the TOTP secret
type plainBox struct{}

func (plainBox) Ready() bool                         { return true }
func (plainBox) KeyVersion() int                     { return 1 }
func (plainBox) Encrypt(p, _ []byte) ([]byte, error) { return p, nil }
func (plainBox) Decrypt(c, _ []byte) ([]byte, error) { return c, nil }
func accessService(t *testing.T, repo port.AuthRepository) *AuthService {
	t.Helper()
	s, err := NewAuthService(repo, plainHasher{}, okCaptcha{}, plainBox{}, nil, fakeGoogle{}, AuthConfig{SessionTTL: time.Hour}, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func addUser(repo *accessRepo, id, email string, status string) {
	repo.users[email] = domain.User{ID: id, Email: email, FullName: "Rosa Quispe", PasswordHash: "h:" + accessPassword, Status: status}
}

func signIn(s *AuthService, email, password string) (SignInResult, error) {
	return s.SignIn(context.Background(), SignInInput{Email: email, Password: password, CaptchaToken: "t"}, accessMeta)
}

func wantActions(t *testing.T, rec *recorder, want ...string) {
	t.Helper()
	if got := rec.actions(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("access events = %v, want %v", got, want)
	}
}

func TestAccessSignInRecordsSessionIPAndAgent(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	result, err := signIn(s, "rosa@colegio.pe", accessPassword)
	if err != nil || result.Session == nil {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
	wantActions(t, rec, domain.AuditSignIn)
	e := rec.events[0]
	if e.UserID != "u1" || e.Entity != domain.AccessEntitySession || e.EntityID != "sess-u1" || e.Method != domain.MFAPassword ||
		e.IP != accessIP || e.UserAgent != accessAgent || e.Summary != "Inició sesión con contraseña" {
		t.Fatalf("event = %+v", e)
	}
}

func TestAccessWrongPasswordCountsAndFifthLocks(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	for i := 1; i <= 4; i++ {
		if _, err := signIn(s, "rosa@colegio.pe", "mala"); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("attempt %d: err = %v", i, err)
		}
	}
	wantActions(t, rec, domain.AuditSignInFailed, domain.AuditSignInFailed, domain.AuditSignInFailed, domain.AuditSignInFailed)
	if e := rec.events[2]; e.Reason != domain.AccessInvalidPassword || e.Attempts != 3 || e.Summary != "Intento fallido: contraseña incorrecta (3 de 5)" || e.Entity != domain.AccessEntityAccount {
		t.Fatalf("third failure = %+v", e)
	}

	// The fifth failure: same answer as before, plus the lockout
	if _, err := signIn(s, "rosa@colegio.pe", "mala"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("fifth attempt: err = %v", err)
	}
	wantActions(t, rec, domain.AuditSignInFailed, domain.AuditSignInFailed, domain.AuditSignInFailed, domain.AuditSignInFailed, domain.AuditSignInFailed, domain.AuditLockout)
	lock := rec.events[5]
	if lock.Attempts != maxFailedSignIns || lock.LockedUntil == nil || lock.Summary != "Cuenta bloqueada 15 min tras 5 intentos fallidos" {
		t.Fatalf("lockout = %+v", lock)
	}
}

func TestAccessAttemptWhileLockedLeavesNoEvent(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	until := time.Now().Add(10 * time.Minute)
	u := repo.users["rosa@colegio.pe"]
	u.LockedUntil = &until
	repo.users["rosa@colegio.pe"] = u
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	if _, err := signIn(s, "rosa@colegio.pe", accessPassword); !errors.Is(err, domain.ErrAccountLocked) {
		t.Fatalf("err = %v", err)
	}
	wantActions(t, rec)
}

func TestAccessUnknownEmailLeavesNoEvent(t *testing.T) {
	s := accessService(t, newAccessRepo())
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	if _, err := signIn(s, "nadie@colegio.pe", accessPassword); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("err = %v", err)
	}
	wantActions(t, rec)
}

func TestAccessSuspendedAndPasswordlessAccounts(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserSuspended)
	repo.users["solo@gmail.com"] = domain.User{ID: "u2", Email: "solo@gmail.com", FullName: "Solo Google", Status: domain.UserActive}
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	if _, err := signIn(s, "rosa@colegio.pe", accessPassword); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("suspended: err = %v", err)
	}
	if _, err := signIn(s, "solo@gmail.com", accessPassword); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("passwordless: err = %v", err)
	}
	wantActions(t, rec, domain.AuditSignInFailed, domain.AuditSignInFailed)
	if rec.events[0].Reason != domain.AccessAccountSuspended || rec.events[1].Reason != domain.AccessPasswordNotSet {
		t.Fatalf("reasons = %q, %q", rec.events[0].Reason, rec.events[1].Reason)
	}
}

func TestAccessTOTPStepRecordsOnlyWhenComplete(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	repo.totp["u1"] = true
	repo.secret = []byte("12345678901234567890")
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	result, err := signIn(s, "rosa@colegio.pe", accessPassword)
	if err != nil || result.Step == nil {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
	// The right password alone is not a sign-in yet
	wantActions(t, rec)

	good := totpCode(repo.secret, totpStep(time.Now()))
	bad := "000000"
	if bad == good {
		bad = "111111"
	}
	if _, err := s.VerifySignIn(context.Background(), result.Step.ChallengeToken, bad, accessMeta); !errors.Is(err, domain.ErrInvalidCode) {
		t.Fatalf("bad code: err = %v", err)
	}
	if _, err := s.VerifySignIn(context.Background(), result.Step.ChallengeToken, good, accessMeta); err != nil {
		t.Fatalf("good code: err = %v", err)
	}
	wantActions(t, rec, domain.AuditSignInFailed, domain.AuditSignIn)
	if rec.events[0].Reason != domain.AccessInvalidCode || rec.events[0].Method != domain.MFATOTP {
		t.Fatalf("failed code = %+v", rec.events[0])
	}
	if rec.events[1].Method != domain.MFATOTP || rec.events[1].Summary != "Inició sesión con verificación en dos pasos" {
		t.Fatalf("sign-in = %+v", rec.events[1])
	}
}

func TestAccessTooManyCodes(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	repo.totp["u1"] = true
	repo.secret = []byte("12345678901234567890")
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)

	result, _ := signIn(s, "rosa@colegio.pe", accessPassword)
	repo.attempts = maxCodeAttempts
	if _, err := s.VerifySignIn(context.Background(), result.Step.ChallengeToken, "123456", accessMeta); !errors.Is(err, domain.ErrChallengeExpired) {
		t.Fatalf("err = %v", err)
	}
	wantActions(t, rec, domain.AuditSignInFailed)
	if rec.events[0].Reason != domain.AccessTooManyCodes {
		t.Fatalf("event = %+v", rec.events[0])
	}
}

func TestAccessGoogleSignInAndSuspended(t *testing.T) {
	repo := newFakeRepo()
	repo.users["rosa@gmail.com"] = domain.User{ID: "u1", Email: "rosa@gmail.com", Status: domain.UserActive}
	s := googleService(t, repo, fakeGoogle{identity: identity("sub-1", "rosa@gmail.com")})
	rec := &recorder{}
	s.SetAccessRecorder(rec)
	if _, err := s.GoogleCallback(context.Background(), "code", verifier, accessMeta); err != nil {
		t.Fatal(err)
	}
	wantActions(t, rec, domain.AuditSignIn)
	if rec.events[0].Method != domain.MFAGoogle || rec.events[0].Summary != "Inició sesión con Google" {
		t.Fatalf("event = %+v", rec.events[0])
	}

	repo = newFakeRepo()
	repo.users["rosa@gmail.com"] = domain.User{ID: "u1", Email: "rosa@gmail.com", Status: domain.UserSuspended}
	s = googleService(t, repo, fakeGoogle{identity: identity("sub-1", "rosa@gmail.com")})
	rec = &recorder{}
	s.SetAccessRecorder(rec)
	if _, err := s.GoogleCallback(context.Background(), "code", verifier, accessMeta); !errors.Is(err, domain.ErrGoogleFailed) {
		t.Fatalf("err = %v", err)
	}
	wantActions(t, rec, domain.AuditSignInFailed)
	if rec.events[0].Reason != domain.AccessAccountSuspended || rec.events[0].Method != domain.MFAGoogle {
		t.Fatalf("event = %+v", rec.events[0])
	}

	// A failed exchange has no account: nothing is recorded
	s = googleService(t, newFakeRepo(), fakeGoogle{err: errors.New("boom")})
	rec = &recorder{}
	s.SetAccessRecorder(rec)
	_, _ = s.GoogleCallback(context.Background(), "code", verifier, accessMeta)
	wantActions(t, rec)
}

func TestAccessSignOut(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	s := accessService(t, repo)
	rec := &recorder{}
	s.SetAccessRecorder(rec)
	result, err := signIn(s, "rosa@colegio.pe", accessPassword)
	if err != nil {
		t.Fatal(err)
	}

	out := domain.RequestMeta{IP: "198.51.100.9", UserAgent: "Safari iPhone"}
	if err := s.SignOut(context.Background(), result.Session.Token, out); err != nil {
		t.Fatal(err)
	}
	// An unknown or already ended session is not an error and leaves nothing
	if err := s.SignOut(context.Background(), result.Session.Token, out); err != nil {
		t.Fatal(err)
	}
	if err := s.SignOut(context.Background(), "", out); err != nil {
		t.Fatal(err)
	}
	wantActions(t, rec, domain.AuditSignIn, domain.AuditSignOut)
	e := rec.events[1]
	if e.EntityID != "sess-u1" || e.IP != out.IP || e.UserAgent != out.UserAgent || e.Summary != "Cerró sesión" {
		t.Fatalf("sign-out = %+v", e)
	}
}

// --- Through AuditService: privacy and resilience ---------------------------------------------------------------

// accessAuditRepo is the audit repository: it keeps what RecordAccess stores, or fails the way the test asks
type accessAuditRepo struct {
	port.AuditRepository
	mu       sync.Mutex
	stored   []domain.AccessEvent
	fail     error
	block    time.Duration
	panics   bool
	eventsOf []string // institution ids Events was asked for
}

func (r *accessAuditRepo) RecordAccess(_ context.Context, e domain.AccessEvent) error {
	if r.panics {
		panic("audit store exploded")
	}
	if r.block > 0 {
		time.Sleep(r.block)
	}
	if r.fail != nil {
		return r.fail
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stored = append(r.stored, e)
	return nil
}

func (r *accessAuditRepo) Events(_ context.Context, institutionID string, _ domain.AuditFilter) ([]domain.AuditEvent, error) {
	r.eventsOf = append(r.eventsOf, institutionID)
	return nil, nil
}

func (r *accessAuditRepo) InstitutionBySlug(_ context.Context, slug string) (domain.Institution, error) {
	return domain.Institution{ID: "inst-" + slug, Slug: slug}, nil
}

// No password, token, code or typed email reaches the stored detail or the log
func TestAccessNeverStoresSecrets(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
	var logs bytes.Buffer
	s, err := NewAuthService(repo, plainHasher{}, okCaptcha{}, plainBox{}, nil, fakeGoogle{}, AuthConfig{SessionTTL: time.Hour}, zerolog.New(&logs))
	if err != nil {
		t.Fatal(err)
	}
	store := &accessAuditRepo{}
	audit := NewAuditService(store, s, zerolog.New(&logs))
	audit.syncAccess = true
	s.SetAccessRecorder(audit)

	_, _ = signIn(s, "rosa@colegio.pe", "Adivinada-999")
	_, _ = signIn(s, "nadie@colegio.pe", "Otra-Clave-1")
	result, err := signIn(s, "rosa@colegio.pe", accessPassword)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SignOut(context.Background(), result.Session.Token, accessMeta); err != nil {
		t.Fatal(err)
	}

	if len(store.stored) != 3 {
		t.Fatalf("stored %d events, want 3 (failure, sign-in, sign-out)", len(store.stored))
	}
	secrets := []string{"Adivinada-999", "Otra-Clave-1", accessPassword, result.Session.Token, string(hashToken(result.Session.Token)), "rosa@colegio.pe", "nadie@colegio.pe"}
	for _, e := range store.stored {
		for k := range e.Changes() {
			switch k {
			case "ip", "user_agent", "method", "reason", "attempts", "locked_until":
			default:
				t.Fatalf("unexpected detail key %q", k)
			}
		}
		dump := e.Summary + e.EntityID + e.Entity
		for _, v := range e.Changes() {
			if str, ok := v.(string); ok {
				dump += str
			}
		}
		for _, secret := range secrets {
			if strings.Contains(dump, secret) {
				t.Fatalf("event %+v carries a secret", e)
			}
		}
	}
	for _, secret := range secrets {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("log carries a secret: %s", logs.String())
		}
	}
}

// A broken, slow or panicking audit store never blocks or fails sign-in and sign-out
func TestAccessAuditFailureNeverBlocksSignInOrOut(t *testing.T) {
	cases := map[string]*accessAuditRepo{
		"error": {fail: errors.New("connection refused")},
		"slow":  {block: 3 * time.Second},
		"panic": {panics: true},
	}
	for name, store := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newAccessRepo()
			addUser(repo, "u1", "rosa@colegio.pe", domain.UserActive)
			logs := syncWriter{w: &bytes.Buffer{}}
			s := accessService(t, repo)
			audit := NewAuditService(store, s, zerolog.New(&logs))
			s.SetAccessRecorder(audit)

			start := time.Now()
			result, err := signIn(s, "rosa@colegio.pe", accessPassword)
			if err != nil || result.Session == nil {
				t.Fatalf("sign-in: result = %+v, err = %v", result, err)
			}
			if _, err := signIn(s, "rosa@colegio.pe", "mala"); !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Fatalf("failed sign-in changed its answer: %v", err)
			}
			if err := s.SignOut(context.Background(), result.Session.Token, accessMeta); err != nil {
				t.Fatalf("sign-out: %v", err)
			}
			if elapsed := time.Since(start); elapsed > time.Second {
				t.Fatalf("flows waited for the audit store: %v", elapsed)
			}
			if len(repo.revoked) != 1 {
				t.Fatal("the session must be revoked")
			}
			if name == "slow" {
				return
			}
			// The failure is logged, without IP or browser
			deadline := time.Now().Add(2 * time.Second)
			for !strings.Contains(readLog(&logs), "access event not recorded") && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
			}
			out := readLog(&logs)
			if !strings.Contains(out, "access event not recorded") {
				t.Fatalf("no error logged: %q", out)
			}
			if strings.Contains(out, accessIP) || strings.Contains(out, accessAgent) {
				t.Fatalf("log carries IP or agent: %q", out)
			}
		})
	}
}

type syncWriter struct {
	mu sync.Mutex
	w  *bytes.Buffer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// IDOR: a director of A asking for B's access log still reads A's
func TestAccessListStaysInTheActiveInstitution(t *testing.T) {
	repo := newAccessRepo()
	addUser(repo, "u1", "dir@a.edu.pe", domain.UserActive)
	a := domain.Institution{ID: "inst-a", Slug: "a"}
	roleID := "ur-a"
	repo.roles = []domain.RoleAssignment{{ID: roleID, RoleCode: "director", Scope: "institution", Institution: &a}}
	s := accessService(t, repo)
	result, err := signIn(s, "dir@a.edu.pe", accessPassword)
	if err != nil {
		t.Fatal(err)
	}
	for k, sess := range repo.sessionOf {
		sess.ActiveUserRoleID = &roleID
		repo.sessionOf[k] = sess
	}
	store := &accessAuditRepo{}
	audit := NewAuditService(store, s, zerolog.Nop())

	if _, err := audit.List(context.Background(), result.Session.Token, "b", domain.AuditFilter{Module: domain.ModuleAccess}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(store.eventsOf, ",") != "inst-a" {
		t.Fatalf("read institutions %v, want only inst-a", store.eventsOf)
	}

	// Secretaría is not an audit reader
	repo.roles[0].RoleCode = "secretary"
	if _, err := audit.List(context.Background(), result.Session.Token, "a", domain.AuditFilter{Module: domain.ModuleAccess}); !errors.Is(err, domain.ErrAuditForbidden) {
		t.Fatalf("secretary: err = %v", err)
	}
}

func readLog(s *syncWriter) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.String()
}
