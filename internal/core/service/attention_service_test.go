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

// ---------- fakes ----------

type fakeCaptcha struct{ ok bool }

func (c fakeCaptcha) Verify(_ context.Context, token, _ string) error {
	if !c.ok || token == "" {
		return domain.ErrCaptchaFailed
	}
	return nil
}

type fakeMailer struct {
	mu   sync.Mutex
	fail bool
	sent []port.Mail
}

func (m *fakeMailer) Send(_ context.Context, mail port.Mail) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errors.New("smtp down")
	}
	m.sent = append(m.sent, mail)
	return nil
}

// fakeAttentionRepo keeps rows in memory; every read is scoped by institution id like the SQL
type fakeAttentionRepo struct {
	port.AttentionRepository
	institutions map[string]domain.Institution // by slug
	contacts     []domain.ContactRequest
	complaints   []domain.Complaint
	counters     map[string]int
	audits       []domain.AuditEvent
	mailStatus   map[string]string
}

func newFakeAttentionRepo() *fakeAttentionRepo {
	return &fakeAttentionRepo{
		institutions: map[string]domain.Institution{
			"inst-a": {ID: "00000000-0000-7000-8000-00000000000a", Slug: "inst-a", Name: "CEBA A", Kind: "eba"},
			"inst-b": {ID: "00000000-0000-7000-8000-00000000000b", Slug: "inst-b", Name: "Colegio B", Kind: "ebr"},
		},
		counters: map[string]int{}, mailStatus: map[string]string{},
	}
}

func (r *fakeAttentionRepo) InstitutionBySlug(_ context.Context, slug string) (domain.Institution, error) {
	i, ok := r.institutions[slug]
	if !ok {
		return domain.Institution{}, domain.ErrNotFound
	}
	return i, nil
}

func (r *fakeAttentionRepo) Provider(_ context.Context, id string) (string, string, error) {
	for _, i := range r.institutions {
		if i.ID == id {
			return i.Name, "Av. Principal 123, Lima", nil
		}
	}
	return "", "", domain.ErrNotFound
}

func (r *fakeAttentionRepo) NonWorkingDays(context.Context, time.Time, time.Time) (map[string]bool, error) {
	return map[string]bool{"2026-12-08": true, "2026-12-09": true, "2026-12-25": true}, nil
}

func (r *fakeAttentionRepo) CreateContactRequest(_ context.Context, c domain.ContactRequest, a domain.AuditEvent) (domain.ContactRequest, error) {
	c.ID = "00000000-0000-7000-8000-0000000000c" + string(rune('0'+len(r.contacts)))
	c.Status, c.MailStatus, c.CreatedAt = domain.ContactNew, domain.MailPending, time.Now()
	r.contacts = append(r.contacts, c)
	a.EntityID = c.ID
	r.audits = append(r.audits, a)
	return c, nil
}

func (r *fakeAttentionRepo) ContactRequest(_ context.Context, institutionID, id string) (domain.ContactRequest, error) {
	for _, c := range r.contacts {
		if c.ID == id && c.InstitutionID == institutionID {
			return c, nil
		}
	}
	return domain.ContactRequest{}, domain.ErrNotFound
}

func (r *fakeAttentionRepo) SetContactStatus(_ context.Context, institutionID, id, status, note, _ string) (domain.ContactRequest, error) {
	for i, c := range r.contacts {
		if c.ID == id && c.InstitutionID == institutionID {
			r.contacts[i].Status, r.contacts[i].StatusNote = status, note
			return r.contacts[i], nil
		}
	}
	return domain.ContactRequest{}, domain.ErrNotFound
}

func (r *fakeAttentionRepo) SetContactMail(_ context.Context, id, status, _ string) error {
	r.mailStatus[id] = status
	return nil
}

func (r *fakeAttentionRepo) FileComplaint(_ context.Context, c domain.Complaint, audit func(domain.Complaint) domain.AuditEvent) (domain.Complaint, error) {
	year := c.FiledAt.In(domain.Lima).Year()
	key := c.InstitutionID + "/" + itoa(year)
	r.counters[key]++
	c.Year, c.Number = year, r.counters[key]
	c.Code = domain.ComplaintCode(year, c.Number)
	c.ID = "00000000-0000-7000-8000-0000000d" + strings.Repeat("0", 4-len(itoa(len(r.complaints)))) + itoa(len(r.complaints))
	c.Status, c.MailStatus, c.ResponseMailStatus = domain.ComplaintPending, domain.MailPending, domain.MailNone
	r.complaints = append(r.complaints, c)
	r.audits = append(r.audits, audit(c))
	return c, nil
}

func (r *fakeAttentionRepo) Complaint(_ context.Context, institutionID, id string) (domain.Complaint, error) {
	for _, c := range r.complaints {
		if c.ID == id && c.InstitutionID == institutionID {
			return c, nil
		}
	}
	return domain.Complaint{}, domain.ErrNotFound
}

func (r *fakeAttentionRepo) AnswerComplaint(_ context.Context, institutionID, id, response, _ string, a domain.AuditEvent) (domain.Complaint, error) {
	for i, c := range r.complaints {
		if c.ID == id && c.InstitutionID == institutionID {
			if c.Status == domain.ComplaintAnswered {
				return domain.Complaint{}, domain.ErrComplaintAnswered
			}
			now := time.Now()
			r.complaints[i].Status, r.complaints[i].Response, r.complaints[i].AnsweredAt = domain.ComplaintAnswered, response, &now
			r.complaints[i].ResponseMailStatus = domain.MailPending
			a.EntityID = id
			r.audits = append(r.audits, a)
			return r.complaints[i], nil
		}
	}
	return domain.Complaint{}, domain.ErrNotFound
}

func (r *fakeAttentionRepo) ComplaintsOfYear(_ context.Context, institutionID string, year int) ([]domain.Complaint, error) {
	var out []domain.Complaint
	for _, c := range r.complaints {
		if c.InstitutionID == institutionID && c.Year == year {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *fakeAttentionRepo) SetComplaintMail(_ context.Context, id, status, _ string) error {
	r.mailStatus[id] = status
	return nil
}

func (r *fakeAttentionRepo) SetComplaintResponseMail(_ context.Context, id, status string) error {
	r.mailStatus["answer:"+id] = status
	return nil
}

// ---------- helpers ----------

var testNow = time.Date(2026, 12, 7, 18, 0, 0, 0, domain.Lima) // Monday

func newAttentionTest(captchaOK bool) (*AttentionService, *fakeAttentionRepo, *fakeMailer) {
	repo, mailer := newFakeAttentionRepo(), &fakeMailer{}
	s := NewAttentionService(repo, fakeCaptcha{ok: captchaOK}, mailer, &AuthService{}, nil, zerolog.Nop())
	s.now = func() time.Time { return testNow }
	s.async = func(f func()) { f() }
	return s, repo, mailer
}

// panelCtx signs the request in as role in institution inst (the request memo answers Principal)
func panelCtx(inst domain.Institution, role string) context.Context {
	ctx := WithRequestMemo(context.Background())
	memo := ctx.Value(requestMemoKey{}).(*requestMemo)
	assignment := domain.RoleAssignment{ID: "ra", RoleCode: role, Institution: &inst}
	memo.put("tok", domain.Me{User: domain.User{ID: "00000000-0000-7000-8000-000000000001", FullName: "Carmen Flores"},
		Roles: []domain.RoleAssignment{assignment}, ActiveRole: &assignment})
	return ctx
}

func validContact() ContactInput {
	return ContactInput{InstitutionSlug: "inst-a", FullName: "  María   Quispe Huamán ", Relation: "guardian", Email: " Maria@Correo.com ",
		Phone: "+51 987 654 321", Topic: "admission", Interest: "Ciclo avanzado", Message: "¿Qué documentos necesito para la matrícula?",
		ConsentAt: testNow.Add(-time.Minute).UTC().Format(time.RFC3339), CaptchaToken: "tok"}
}

func validComplaint() ComplaintInput {
	amount := 350.5
	return ComplaintInput{InstitutionSlug: "inst-a", FullName: "JUAN CARLOS MENDOZA", DocumentType: "dni", DocumentNumber: "12345678",
		Address: "AV. LOS ÁLAMOS 123, LIMA", Phone: "987654321", Email: "juan@correo.com", ServiceDescription: "Matrícula 2026",
		Amount: &amount, Kind: "claim", Detail: "No me entregaron la constancia pagada.", Request: "Entrega de la constancia",
		AcceptedAt: testNow.UTC().Format(time.RFC3339), CaptchaToken: "tok"}
}

func fieldsOf(err error) map[string]string {
	var de *domain.Error
	if errors.As(err, &de) {
		return de.Fields
	}
	return nil
}

// ---------- public forms ----------

func TestContactRequestRequiresCaptcha(t *testing.T) {
	s, repo, _ := newAttentionTest(false)
	if _, err := s.CreateContactRequest(context.Background(), validContact(), domain.RequestMeta{IP: "190.1.2.3"}); !errors.Is(err, domain.ErrCaptchaFailed) {
		t.Fatalf("err = %v", err)
	}
	s, repo, _ = newAttentionTest(true)
	in := validContact()
	in.CaptchaToken = ""
	if _, err := s.CreateContactRequest(context.Background(), in, domain.RequestMeta{}); !errors.Is(err, domain.ErrCaptchaFailed) {
		t.Fatalf("missing token: err = %v", err)
	}
	if len(repo.contacts) != 0 {
		t.Fatal("stored without captcha")
	}
}

func TestContactRequestValidation(t *testing.T) {
	s, _, _ := newAttentionTest(true)
	in := ContactInput{InstitutionSlug: "inst-a", FullName: "M", Relation: "boss", Email: "nope", Phone: "12", Topic: "x", Message: "corto",
		ConsentAt: testNow.Add(time.Hour).Format(time.RFC3339), CaptchaToken: "tok"}
	_, err := s.CreateContactRequest(context.Background(), in, domain.RequestMeta{})
	fields := fieldsOf(err)
	for _, f := range []string{"full_name", "relation", "email", "phone", "topic", "message", "consent_at"} {
		if fields[f] == "" {
			t.Errorf("no error for %s: %v", f, fields)
		}
	}
	// Header injection through the address is refused
	in = validContact()
	in.Email = "a@b.com\r\nBcc: x@y.com"
	if fieldsOf(mustErr(s.CreateContactRequest(context.Background(), in, domain.RequestMeta{})))["email"] == "" {
		t.Error("CRLF email accepted")
	}
}

func mustErr[T any](_ T, err error) error { return err }

func TestContactRequestStoredAndAcknowledged(t *testing.T) {
	s, repo, mailer := newAttentionTest(true)
	r, err := s.CreateContactRequest(context.Background(), validContact(), domain.RequestMeta{IP: "190.1.2.3", UserAgent: "test"})
	if err != nil {
		t.Fatal(err)
	}
	stored := repo.contacts[0]
	if stored.InstitutionID != repo.institutions["inst-a"].ID || stored.FullName != "María Quispe Huamán" || stored.Email != "maria@correo.com" ||
		stored.Phone != "+51987654321" || stored.ClientIP != "190.1.2.3" {
		t.Fatalf("stored %+v", stored)
	}
	if len(repo.audits) != 1 || repo.audits[0].Module != "contact" || repo.audits[0].Action != domain.AuditCreate ||
		strings.Contains(repo.audits[0].Summary, "María") || repo.audits[0].UserID != "" {
		t.Fatalf("audit %+v", repo.audits)
	}
	if len(mailer.sent) != 1 || mailer.sent[0].To != "maria@correo.com" || repo.mailStatus[r.ID] != domain.MailSent {
		t.Fatalf("mail %+v status %q", mailer.sent, repo.mailStatus[r.ID])
	}
}

func TestUnknownInstitution(t *testing.T) {
	s, _, _ := newAttentionTest(true)
	in := validContact()
	in.InstitutionSlug = "no-existe"
	if _, err := s.CreateContactRequest(context.Background(), in, domain.RequestMeta{}); !errors.Is(err, domain.ErrInstitutionNotFound) {
		t.Fatalf("err = %v", err)
	}
	c := validComplaint()
	c.InstitutionSlug = ""
	if _, err := s.FileComplaint(context.Background(), c, domain.RequestMeta{}); !errors.Is(err, domain.ErrInstitutionNotFound) {
		t.Fatalf("complaint err = %v", err)
	}
}

func TestFileComplaint(t *testing.T) {
	s, repo, mailer := newAttentionTest(true)
	c, err := s.FileComplaint(context.Background(), validComplaint(), domain.RequestMeta{IP: "190.1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	// Monday 2026-12-07 with 8, 9 and 25 December off: the 15th business day is Thursday 31
	if c.Code != "LR-2026-00001" || c.DueOn.Format(time.DateOnly) != "2026-12-31" || *c.AmountCents != 35050 || c.ProviderName != "CEBA A" {
		t.Fatalf("complaint %+v", c)
	}
	second, _ := s.FileComplaint(context.Background(), validComplaint(), domain.RequestMeta{})
	if second.Code != "LR-2026-00002" {
		t.Fatalf("second code %s", second.Code)
	}
	other := validComplaint()
	other.InstitutionSlug = "inst-b"
	if b, _ := s.FileComplaint(context.Background(), other, domain.RequestMeta{}); b.Code != "LR-2026-00001" {
		t.Fatalf("institution B starts its own book: %s", b.Code)
	}
	if len(mailer.sent) != 3 || !strings.Contains(mailer.sent[0].Subject, "LR-2026-00001") || !strings.Contains(mailer.sent[0].Text, "31/12/2026") {
		t.Fatalf("copy mail %+v", mailer.sent[0])
	}
	if repo.audits[0].Module != "complaints" || !strings.Contains(repo.audits[0].Summary, "LR-2026-00001") || strings.Contains(repo.audits[0].Summary, "JUAN") {
		t.Fatalf("audit %+v", repo.audits[0])
	}
}

func TestFileComplaintValidation(t *testing.T) {
	s, _, _ := newAttentionTest(true)
	bad := -1.0
	guardian := "X"
	in := ComplaintInput{InstitutionSlug: "inst-a", DocumentType: "ruc", DocumentNumber: "123", Phone: "1", Email: "x", Amount: &bad,
		GuardianName: &guardian, Kind: "otra", AcceptedAt: "ayer", CaptchaToken: "tok"}
	fields := fieldsOf(mustErr(s.FileComplaint(context.Background(), in, domain.RequestMeta{})))
	for _, f := range []string{"full_name", "document_number", "address", "phone", "email", "guardian_name", "service_description", "amount", "kind",
		"detail", "request", "accepted_at"} {
		if fields[f] == "" {
			t.Errorf("no error for %s", f)
		}
	}
	in = validComplaint()
	cents := 10.555
	in.Amount = &cents
	if fieldsOf(mustErr(s.FileComplaint(context.Background(), in, domain.RequestMeta{})))["amount"] == "" {
		t.Error("three decimals accepted")
	}
	in = validComplaint()
	in.DocumentType = "dni"
	in.DocumentNumber = "1234567"
	if fieldsOf(mustErr(s.FileComplaint(context.Background(), in, domain.RequestMeta{})))["document_number"] == "" {
		t.Error("7-digit DNI accepted")
	}
}

// A failing SMTP never loses the sheet: it is stored, the answer is the code, and the copy is marked failed
func TestComplaintSurvivesMailFailure(t *testing.T) {
	s, repo, mailer := newAttentionTest(true)
	mailer.fail = true
	c, err := s.FileComplaint(context.Background(), validComplaint(), domain.RequestMeta{})
	if err != nil {
		t.Fatalf("mail failure surfaced: %v", err)
	}
	if len(repo.complaints) != 1 || c.Code != "LR-2026-00001" || repo.mailStatus[c.ID] != domain.MailFailed {
		t.Fatalf("complaints %d status %q", len(repo.complaints), repo.mailStatus[c.ID])
	}
}

// ---------- panel ----------

func TestAttentionRoles(t *testing.T) {
	s, repo, _ := newAttentionTest(true)
	instA := repo.institutions["inst-a"]
	for _, role := range []string{"teacher", "treasurer", "academic_coordinator", "student", "guardian"} {
		if _, err := s.ListComplaints(panelCtx(instA, role), "tok", "inst-a", domain.ComplaintFilter{}); !errors.Is(err, domain.ErrAttentionForbidden) {
			t.Errorf("%s: err = %v", role, err)
		}
		if _, _, err := s.ExportComplaints(panelCtx(instA, role), "tok", "inst-a", 2026); !errors.Is(err, domain.ErrAttentionForbidden) {
			t.Errorf("%s export: err = %v", role, err)
		}
	}
}

// A secretary of A naming institution B still works on A, and an id of B is not found (IDOR)
func TestAttentionIsolation(t *testing.T) {
	s, repo, _ := newAttentionTest(true)
	other := validComplaint()
	other.InstitutionSlug = "inst-b"
	b, _ := s.FileComplaint(context.Background(), other, domain.RequestMeta{})
	contactIn := validContact()
	contactIn.InstitutionSlug = "inst-b"
	bc, _ := s.CreateContactRequest(context.Background(), contactIn, domain.RequestMeta{})
	ctx := panelCtx(repo.institutions["inst-a"], "secretary")
	if !validUUID(b.ID) || !validUUID(bc.ID) {
		t.Fatalf("fake ids must be UUIDs: %s %s", b.ID, bc.ID)
	}
	if _, err := s.GetComplaint(ctx, "tok", "inst-b", b.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("read B: %v", err)
	}
	if _, err := s.AnswerComplaint(ctx, "tok", "inst-b", b.ID, "Respuesta de otra institución"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("answer B: %v", err)
	}
	if _, err := s.SetContactRequestStatus(ctx, "tok", "inst-b", bc.ID, domain.ContactArchived, ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("status B: %v", err)
	}
	if _, err := s.GetContactRequest(ctx, "tok", "inst-a", "' OR 1=1 --"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("bad id: %v", err)
	}
	if repo.complaints[0].Status != domain.ComplaintPending || repo.contacts[0].Status != domain.ContactNew {
		t.Fatal("B was modified")
	}
}

func TestAnswerComplaintOnce(t *testing.T) {
	s, repo, mailer := newAttentionTest(true)
	c, _ := s.FileComplaint(context.Background(), validComplaint(), domain.RequestMeta{})
	ctx := panelCtx(repo.institutions["inst-a"], "director")
	if _, err := s.AnswerComplaint(ctx, "tok", "inst-a", c.ID, "corta"); fieldsOf(err)["response"] == "" {
		t.Fatalf("short answer: %v", err)
	}
	d, err := s.AnswerComplaint(ctx, "tok", "inst-a", c.ID, "Se entregó la constancia el 10/12/2026 en secretaría.")
	if err != nil || d.Complaint.Status != domain.ComplaintAnswered {
		t.Fatalf("answer: %+v %v", d, err)
	}
	if _, err := s.AnswerComplaint(ctx, "tok", "inst-a", c.ID, "Otra respuesta distinta y posterior."); !errors.Is(err, domain.ErrComplaintAnswered) {
		t.Fatalf("second answer: %v", err)
	}
	last := mailer.sent[len(mailer.sent)-1]
	if !strings.HasPrefix(last.Subject, "Respuesta a tu hoja") || repo.mailStatus["answer:"+c.ID] != domain.MailSent {
		t.Fatalf("answer mail %q status %q", last.Subject, repo.mailStatus["answer:"+c.ID])
	}
	audit := repo.audits[len(repo.audits)-1]
	if audit.Action != domain.AuditUpdate || audit.UserID == "" || audit.Role != "director" {
		t.Fatalf("answer audit %+v", audit)
	}
}

func TestExportComplaintsCSV(t *testing.T) {
	s, repo, _ := newAttentionTest(true)
	in := validComplaint()
	in.Detail = "=HYPERLINK(\"http://x\") detalle largo"
	if _, err := s.FileComplaint(context.Background(), in, domain.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	name, content, err := s.ExportComplaints(panelCtx(repo.institutions["inst-a"], "secretary"), "tok", "inst-a", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if name != "libro-de-reclamaciones-inst-a-2026.csv" || !bytes.HasPrefix(content, []byte("\xEF\xBB\xBF")) {
		t.Fatalf("name %s prefix %q", name, content[:3])
	}
	text := string(content)
	if !strings.Contains(text, "LR-2026-00001") || !strings.Contains(text, "350.50") || !strings.Contains(text, "'=HYPERLINK") {
		t.Fatalf("csv %s", text)
	}
}
