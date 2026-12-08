package port

import (
	"context"
	"time"

	"api/internal/core/domain"
)

// AttentionRepository is the attention schema in PostgreSQL: contact requests and the Libro de Reclamaciones. Every
// read and write of the panel takes the institution id, so a row of another institution is never found
type AttentionRepository interface {
	// InstitutionBySlug finds an active institution
	InstitutionBySlug(ctx context.Context, slug string) (domain.Institution, error)
	// Provider is the name and address the institution's public site shows (its own name when it has no site)
	Provider(ctx context.Context, institutionID string) (name, address string, err error)
	// NonWorkingDays are the national non-working days between from and to (inclusive), keyed "2006-01-02"
	NonWorkingDays(ctx context.Context, from, to time.Time) (map[string]bool, error)

	// CreateContactRequest stores the request and its audit event in one transaction
	CreateContactRequest(ctx context.Context, r domain.ContactRequest, audit domain.AuditEvent) (domain.ContactRequest, error)
	ContactRequests(ctx context.Context, institutionID string, f domain.ContactFilter) ([]domain.ContactRequest, error)
	ContactRequest(ctx context.Context, institutionID, id string) (domain.ContactRequest, error)
	SetContactStatus(ctx context.Context, institutionID, id, status, note, userID string) (domain.ContactRequest, error)
	SetContactMail(ctx context.Context, id, status, errorCode string) error

	// FileComplaint numbers the sheet (gapless per institution and year), stores it and its audit event in one
	// transaction. c.FiledAt and c.DueOn come set; Year, Number and Code are assigned here
	FileComplaint(ctx context.Context, c domain.Complaint, audit func(domain.Complaint) domain.AuditEvent) (domain.Complaint, error)
	Complaints(ctx context.Context, institutionID string, f domain.ComplaintFilter) ([]domain.Complaint, error)
	Complaint(ctx context.Context, institutionID, id string) (domain.Complaint, error)
	// ComplaintsOfYear is the whole book of a year, by number (export)
	ComplaintsOfYear(ctx context.Context, institutionID string, year int) ([]domain.Complaint, error)
	// AnswerComplaint writes the answer once, with its audit event, in one transaction; ErrComplaintAnswered when it
	// already has one
	AnswerComplaint(ctx context.Context, institutionID, id, response, userID string, audit domain.AuditEvent) (domain.Complaint, error)
	SetComplaintMail(ctx context.Context, id, status, errorCode string) error
	SetComplaintResponseMail(ctx context.Context, id, status string) error
	AttentionSummary(ctx context.Context, institutionID string, today, dueSoonUntil time.Time) (domain.AttentionSummary, error)
}
