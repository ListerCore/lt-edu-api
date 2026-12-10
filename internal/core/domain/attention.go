package domain

import (
	"fmt"
	"time"
	_ "time/tzdata" // America/Lima on hosts without zoneinfo
)

// Public attention (M01 C3 contact form, M01 C5 Libro de Reclamaciones): what visitors of an institution's site send,
// and how dirección and secretaría answer it from the panel

// Contact request states (attention.contact_requests.status)
const (
	ContactNew        = "new"
	ContactInProgress = "in_progress"
	ContactAnswered   = "answered"
	ContactArchived   = "archived"
)

// Complaint sheet states (attention.complaints.status)
const (
	ComplaintPending  = "pending"
	ComplaintAnswered = "answered"
)

// Complaint kinds: a reclamo is about the contracted service, a queja about the attention received
const (
	ComplaintKindClaim     = "claim"
	ComplaintKindComplaint = "complaint"
)

// Mail delivery states of the acknowledgement, the sheet copy and the answer
const (
	MailNone    = "none"
	MailPending = "pending"
	MailSent    = "sent"
	MailFailed  = "failed"
	MailSkipped = "skipped"
)

// ComplaintTermDays is the legal answer term in business days
const ComplaintTermDays = 15

var (
	ContactRelations = map[string]bool{"applicant": true, "guardian": true, "other": true}
	ContactTopics    = map[string]bool{"admission": true, "academic": true, "payments": true, "documents": true, "platform": true, "other": true}
	ContactStatuses  = map[string]bool{ContactNew: true, ContactInProgress: true, ContactAnswered: true, ContactArchived: true}
	DocumentTypes    = map[string]bool{"dni": true, "ce": true, "passport": true, "ruc": true}
	ComplaintKinds   = map[string]bool{ComplaintKindClaim: true, ComplaintKindComplaint: true}
)

// ContactRequest is one inquiry sent from the public contact form
type ContactRequest struct {
	ID                string
	InstitutionID     string
	FullName          string
	Relation          string
	Email             string
	Phone             string
	Topic             string
	Interest          string
	Message           string
	ConsentAt         time.Time
	ConsentRecordedAt time.Time
	Status            string
	StatusNote        string
	HandledByName     string
	HandledAt         *time.Time
	MailStatus        string
	MailSentAt        *time.Time
	ClientIP          string
	UserAgent         string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Complaint is one sheet of the Libro de Reclamaciones
type Complaint struct {
	ID                 string
	InstitutionID      string
	Year               int
	Number             int
	Code               string
	ProviderName       string
	ProviderAddress    string
	FullName           string
	DocumentType       string
	DocumentNumber     string
	Address            string
	Phone              string
	Email              string
	GuardianName       string
	ServiceDescription string
	// Amount in cents; nil when the consumer claimed no amount
	AmountCents        *int64
	Kind               string
	Detail             string
	Request            string
	AcceptedAt         time.Time
	FiledAt            time.Time
	DueOn              time.Time
	Status             string
	Response           string
	AnsweredAt         *time.Time
	AnsweredByName     string
	MailStatus         string
	MailSentAt         *time.Time
	ResponseMailStatus string
	ClientIP           string
	UserAgent          string
}

// ComplaintCode is the printed sheet number: LR-2026-00001
func ComplaintCode(year, number int) string {
	return fmt.Sprintf("LR-%04d-%05d", year, number)
}

// ContactFilter narrows the inbox. Before pages backwards: rows strictly older than (BeforeAt, BeforeID)
type ContactFilter struct {
	Status   string
	Topic    string
	From, To *time.Time
	BeforeAt *time.Time
	BeforeID string
	Limit    int
}

// Complaint due filters
const (
	DueAny     = "any"
	DueOpen    = "open"
	DueSoon    = "due_soon"
	DueOverdue = "overdue"
)

// ComplaintFilter narrows the book. Today is the Lima date the due filters compare against; DueSoonUntil the last
// day counted as "por vencer"
type ComplaintFilter struct {
	Year         int
	Status       string
	Due          string
	Today        time.Time
	DueSoonUntil time.Time
	BeforeAt     *time.Time
	BeforeID     string
	Limit        int
}

// AttentionSummary feeds the panel badges
type AttentionSummary struct {
	NewContactRequests int
	PendingComplaints  int
	DueSoonComplaints  int
	OverdueComplaints  int
}

// Lima is the zone of every civil date of the book (filing year, due date)
var Lima = func() *time.Location {
	loc, err := time.LoadLocation("America/Lima")
	if err != nil {
		return time.FixedZone("PET", -5*60*60)
	}
	return loc
}()

// CivilDate is t's calendar day in Lima, at midnight UTC (how pgx reads and writes date columns)
func CivilDate(t time.Time) time.Time {
	y, m, d := t.In(Lima).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// AddBusinessDays counts n business days after the civil day of from (day 0 is the filing day itself, whatever day it
// is): Monday to Friday that are not in nonWorking (keys "2006-01-02"). Returns the civil date of the n-th one
func AddBusinessDays(from time.Time, n int, nonWorking map[string]bool) time.Time {
	day := CivilDate(from)
	for counted := 0; counted < n; {
		day = day.AddDate(0, 0, 1)
		if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
			continue
		}
		if nonWorking[day.Format(time.DateOnly)] {
			continue
		}
		counted++
	}
	return day
}

// BusinessDaysLeft counts the business days from today (exclusive) to due (inclusive); negative when overdue (the
// business days elapsed after due, as a negative number)
func BusinessDaysLeft(today, due time.Time, nonWorking map[string]bool) int {
	today, due = CivilDate(today), time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, time.UTC)
	isWorking := func(d time.Time) bool {
		wd := d.Weekday()
		return wd != time.Saturday && wd != time.Sunday && !nonWorking[d.Format(time.DateOnly)]
	}
	count := 0
	if !due.Before(today) {
		for d := today.AddDate(0, 0, 1); !d.After(due); d = d.AddDate(0, 0, 1) {
			if isWorking(d) {
				count++
			}
		}
		return count
	}
	for d := due.AddDate(0, 0, 1); !d.After(today); d = d.AddDate(0, 0, 1) {
		if isWorking(d) {
			count--
		}
	}
	return count
}

var (
	ErrInstitutionNotFound  = newError(KindNotFound, "institution_not_found", "No encontramos la institución de este sitio. Escríbenos por correo.")
	ErrAttentionForbidden   = newError(KindForbidden, "attention_forbidden", "Solo dirección y secretaría atienden las consultas y el Libro de Reclamaciones.")
	ErrComplaintAnswered    = newError(KindConflict, "complaint_answered", "Esta hoja ya tiene una respuesta registrada y no se puede cambiar.")
	ErrComplaintNotAnswered = newError(KindConflict, "complaint_not_answered", "Esta hoja todavía no tiene respuesta.")
)
