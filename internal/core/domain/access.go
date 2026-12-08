package domain

import "time"

// Configuración › Auditoría › Accesos: sign-ins and sign-outs, kept in audit.events under this module
const ModuleAccess = "access"

// Access actions (audit.events.action, migration 0045)
const (
	AuditSignIn       = "sign_in"
	AuditSignInFailed = "sign_in_failed"
	AuditSignOut      = "sign_out"
	AuditLockout      = "lockout"
)

// Entities of access events: a session (sign_in, sign_out) or the account (failures, lockout)
const (
	AccessEntitySession = "session"
	AccessEntityAccount = "account"
)

// Why a sign-in failed (changes.reason)
const (
	AccessInvalidPassword  = "invalid_password"
	AccessPasswordNotSet   = "password_not_set"
	AccessAccountSuspended = "account_suspended"
	AccessInvalidCode      = "invalid_code"
	AccessTooManyCodes     = "too_many_codes"
)

// AccessEvent is one sign-in, failed attempt, lockout or sign-out of an existing account. It has no field for a
// password, token, code or the typed email, so none can reach the audit log by mistake
type AccessEvent struct {
	UserID   string
	Action   string
	Entity   string
	EntityID string
	Summary  string
	IP       string
	// Cut to 512 runes when stored, as in iam.sessions
	UserAgent string
	// password | google | totp | recovery_code; empty when it does not apply
	Method string
	// One of the Access* reasons; failures only
	Reason string
	// Failed attempts in the current streak (password failures and lockout)
	Attempts    int
	LockedUntil *time.Time
}

// Changes is the whitelisted detail stored in audit.events.changes
func (e AccessEvent) Changes() map[string]any {
	ua := e.UserAgent
	if r := []rune(ua); len(r) > 512 {
		ua = string(r[:512])
	}
	out := map[string]any{"ip": e.IP, "user_agent": ua}
	if e.Method != "" {
		out["method"] = e.Method
	}
	if e.Reason != "" {
		out["reason"] = e.Reason
	}
	if e.Attempts > 0 {
		out["attempts"] = e.Attempts
	}
	if e.LockedUntil != nil {
		out["locked_until"] = e.LockedUntil.UTC().Format(time.RFC3339)
	}
	return out
}
