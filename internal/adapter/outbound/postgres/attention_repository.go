package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"api/internal/core/domain"
	"api/internal/core/port"
)

// AttentionRepository implements port.AttentionRepository over the attention schema
type AttentionRepository struct {
	c *Client
}

func NewAttentionRepository(c *Client) *AttentionRepository {
	return &AttentionRepository{c: c}
}

var _ port.AttentionRepository = (*AttentionRepository)(nil)

func (r *AttentionRepository) InstitutionBySlug(ctx context.Context, slug string) (domain.Institution, error) {
	var i domain.Institution
	err := r.c.pool.QueryRow(ctx, `SELECT id, slug, name, kind FROM iam.institutions WHERE slug = $1 AND is_active`, slug).
		Scan(&i.ID, &i.Slug, &i.Name, &i.Kind)
	return i, notFound(err)
}

func (r *AttentionRepository) Provider(ctx context.Context, institutionID string) (string, string, error) {
	var name, address string
	err := r.c.pool.QueryRow(ctx, `SELECT coalesce(nullif(btrim(s.display_name), ''), i.name),
		btrim(concat_ws(', ', nullif(btrim(s.address), ''), nullif(btrim(s.city), '')))
		FROM iam.institutions i LEFT JOIN iam.institution_sites s ON s.institution_id = i.id WHERE i.id = $1`, institutionID).
		Scan(&name, &address)
	return name, address, notFound(err)
}

func (r *AttentionRepository) NonWorkingDays(ctx context.Context, from, to time.Time) (map[string]bool, error) {
	rows, err := r.c.pool.Query(ctx, `SELECT day FROM attention.non_working_days WHERE day BETWEEN $1 AND $2`, from, to)
	if err != nil {
		return nil, err
	}
	days, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(days))
	for _, d := range days {
		out[d.Format(time.DateOnly)] = true
	}
	return out, nil
}

// insertAudit writes one audit.events row inside tx (the public forms have no user: user_id NULL)
func insertAudit(ctx context.Context, tx pgx.Tx, e domain.AuditEvent) error {
	changes := []byte("{}")
	if len(e.Changes) > 0 {
		b, err := json.Marshal(e.Changes)
		if err != nil {
			return err
		}
		changes = b
	}
	_, err := tx.Exec(ctx, `INSERT INTO audit.events (institution_id, user_id, user_name, role, module, action, entity, entity_id, summary, changes)
		VALUES ($1::uuid, $2::uuid, coalesce(nullif($3, ''), (SELECT full_name FROM iam.users WHERE id = $2::uuid), ''), $4, $5, $6, $7, $8, $9, $10)`,
		nilIfEmpty(e.InstitutionID), nilIfEmpty(e.UserID), e.UserName, e.Role, e.Module, e.Action, e.Entity, e.EntityID, e.Summary, changes)
	return err
}

// ---------- contact requests ----------

const contactColumns = `id, institution_id, full_name, relation, email, coalesce(phone, ''), topic, coalesce(interest, ''), message, consent_at,
	consent_recorded_at, status, status_note, handled_by_name, handled_at, mail_status, mail_sent_at, coalesce(host(client_ip), ''), user_agent,
	created_at, updated_at`

func scanContact(row pgx.Row) (domain.ContactRequest, error) {
	var c domain.ContactRequest
	err := row.Scan(&c.ID, &c.InstitutionID, &c.FullName, &c.Relation, &c.Email, &c.Phone, &c.Topic, &c.Interest, &c.Message, &c.ConsentAt,
		&c.ConsentRecordedAt, &c.Status, &c.StatusNote, &c.HandledByName, &c.HandledAt, &c.MailStatus, &c.MailSentAt, &c.ClientIP, &c.UserAgent,
		&c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (r *AttentionRepository) CreateContactRequest(ctx context.Context, c domain.ContactRequest, audit domain.AuditEvent) (domain.ContactRequest, error) {
	var out domain.ContactRequest
	err := pgx.BeginFunc(ctx, r.c.pool, func(tx pgx.Tx) error {
		var err error
		out, err = scanContact(tx.QueryRow(ctx, `INSERT INTO attention.contact_requests (institution_id, full_name, relation, email, phone, topic,
			interest, message, consent_at, client_ip, user_agent)
			VALUES ($1, $2, $3, $4, nullif($5, ''), $6, nullif($7, ''), $8, $9, $10, $11)
			RETURNING `+contactColumns,
			c.InstitutionID, c.FullName, c.Relation, c.Email, c.Phone, c.Topic, c.Interest, c.Message, c.ConsentAt, inet(c.ClientIP), c.UserAgent))
		if err != nil {
			return err
		}
		audit.EntityID = out.ID
		return insertAudit(ctx, tx, audit)
	})
	return out, err
}

func (r *AttentionRepository) ContactRequests(ctx context.Context, institutionID string, f domain.ContactFilter) ([]domain.ContactRequest, error) {
	args := []any{institutionID}
	where := `institution_id = $1`
	add := func(cond string, v any) {
		args = append(args, v)
		where += " AND " + cond + " $" + strconv.Itoa(len(args))
	}
	if f.Status != "" {
		add("status =", f.Status)
	}
	if f.Topic != "" {
		add("topic =", f.Topic)
	}
	if f.From != nil {
		add("created_at >=", *f.From)
	}
	if f.To != nil {
		add("created_at <", *f.To)
	}
	if f.BeforeAt != nil {
		args = append(args, *f.BeforeAt, f.BeforeID)
		where += " AND (created_at, id) < ($" + strconv.Itoa(len(args)-1) + ", $" + strconv.Itoa(len(args)) + "::uuid)"
	}
	args = append(args, f.Limit)
	rows, err := r.c.pool.Query(ctx, `SELECT `+contactColumns+` FROM attention.contact_requests WHERE `+where+
		` ORDER BY created_at DESC, id DESC LIMIT $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ContactRequest, error) { return scanContact(row) })
}

func (r *AttentionRepository) ContactRequest(ctx context.Context, institutionID, id string) (domain.ContactRequest, error) {
	c, err := scanContact(r.c.pool.QueryRow(ctx, `SELECT `+contactColumns+` FROM attention.contact_requests WHERE institution_id = $1 AND id = $2`,
		institutionID, id))
	return c, notFound(err)
}

func (r *AttentionRepository) SetContactStatus(ctx context.Context, institutionID, id, status, note, userID string) (domain.ContactRequest, error) {
	c, err := scanContact(r.c.pool.QueryRow(ctx, `UPDATE attention.contact_requests SET status = $3, status_note = $4, handled_by = $5::uuid,
		handled_by_name = coalesce((SELECT full_name FROM iam.users WHERE id = $5::uuid), ''), handled_at = now(), updated_at = now()
		WHERE institution_id = $1 AND id = $2 RETURNING `+contactColumns, institutionID, id, status, note, nilIfEmpty(userID)))
	return c, notFound(err)
}

func (r *AttentionRepository) SetContactMail(ctx context.Context, id, status, errorCode string) error {
	_, err := r.c.pool.Exec(ctx, `UPDATE attention.contact_requests SET mail_status = $2::text, mail_error = $3::text, mail_attempts = mail_attempts + 1,
		mail_sent_at = CASE WHEN $2::text = 'sent' THEN now() ELSE mail_sent_at END, updated_at = now() WHERE id = $1`, id, status, errorCode)
	return err
}

// ---------- complaints ----------

const complaintColumns = `id, institution_id, year, number, code, provider_name, provider_address, full_name, document_type, document_number,
	address, phone, email, coalesce(guardian_name, ''), service_description, (amount * 100)::bigint, kind, detail, request, accepted_at,
	filed_at, due_on, status, coalesce(response, ''), answered_at, coalesce(answered_by_name, ''), mail_status, mail_sent_at,
	response_mail_status, coalesce(host(client_ip), ''), user_agent`

func scanComplaint(row pgx.Row) (domain.Complaint, error) {
	var c domain.Complaint
	var year, number int32
	err := row.Scan(&c.ID, &c.InstitutionID, &year, &number, &c.Code, &c.ProviderName, &c.ProviderAddress, &c.FullName, &c.DocumentType,
		&c.DocumentNumber, &c.Address, &c.Phone, &c.Email, &c.GuardianName, &c.ServiceDescription, &c.AmountCents, &c.Kind, &c.Detail,
		&c.Request, &c.AcceptedAt, &c.FiledAt, &c.DueOn, &c.Status, &c.Response, &c.AnsweredAt, &c.AnsweredByName, &c.MailStatus,
		&c.MailSentAt, &c.ResponseMailStatus, &c.ClientIP, &c.UserAgent)
	c.Year, c.Number = int(year), int(number)
	return c, err
}

func (r *AttentionRepository) FileComplaint(ctx context.Context, c domain.Complaint, audit func(domain.Complaint) domain.AuditEvent) (domain.Complaint, error) {
	year := c.FiledAt.In(domain.Lima).Year()
	var out domain.Complaint
	err := pgx.BeginFunc(ctx, r.c.pool, func(tx pgx.Tx) error {
		// The counter row stays locked until COMMIT: sheets of one institution and year are numbered one at a time,
		// and a rolled back sheet gives its number back
		var number int32
		if err := tx.QueryRow(ctx, `INSERT INTO attention.complaint_counters (institution_id, year, last_number) VALUES ($1, $2, 1)
			ON CONFLICT (institution_id, year) DO UPDATE SET last_number = attention.complaint_counters.last_number + 1
			RETURNING last_number`, c.InstitutionID, year).Scan(&number); err != nil {
			return err
		}
		var err error
		out, err = scanComplaint(tx.QueryRow(ctx, `INSERT INTO attention.complaints (institution_id, year, number, code, provider_name,
			provider_address, full_name, document_type, document_number, address, phone, email, guardian_name, service_description, amount,
			kind, detail, request, accepted_at, filed_at, due_on, client_ip, user_agent)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, nullif($13, ''), $14, ($15::bigint)::numeric / 100, $16, $17, $18, $19,
				$20, $21, $22, $23)
			RETURNING `+complaintColumns,
			c.InstitutionID, year, number, domain.ComplaintCode(year, int(number)), c.ProviderName, c.ProviderAddress, c.FullName, c.DocumentType,
			c.DocumentNumber, c.Address, c.Phone, c.Email, c.GuardianName, c.ServiceDescription, c.AmountCents, c.Kind, c.Detail, c.Request,
			c.AcceptedAt, c.FiledAt, c.DueOn, inet(c.ClientIP), c.UserAgent))
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, audit(out))
	})
	return out, err
}

func (r *AttentionRepository) Complaints(ctx context.Context, institutionID string, f domain.ComplaintFilter) ([]domain.Complaint, error) {
	args := []any{institutionID}
	where := `institution_id = $1`
	add := func(cond string, v any) {
		args = append(args, v)
		where += " AND " + cond + " $" + strconv.Itoa(len(args))
	}
	if f.Year > 0 {
		add("year =", f.Year)
	}
	if f.Status != "" {
		add("status =", f.Status)
	}
	switch f.Due {
	case domain.DueOpen:
		where += " AND status = 'pending'"
	case domain.DueSoon:
		where += " AND status = 'pending'"
		add("due_on >=", f.Today)
		add("due_on <=", f.DueSoonUntil)
	case domain.DueOverdue:
		where += " AND status = 'pending'"
		add("due_on <", f.Today)
	}
	if f.BeforeAt != nil {
		args = append(args, *f.BeforeAt, f.BeforeID)
		where += " AND (filed_at, id) < ($" + strconv.Itoa(len(args)-1) + ", $" + strconv.Itoa(len(args)) + "::uuid)"
	}
	args = append(args, f.Limit)
	rows, err := r.c.pool.Query(ctx, `SELECT `+complaintColumns+` FROM attention.complaints WHERE `+where+
		` ORDER BY filed_at DESC, id DESC LIMIT $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Complaint, error) { return scanComplaint(row) })
}

func (r *AttentionRepository) Complaint(ctx context.Context, institutionID, id string) (domain.Complaint, error) {
	c, err := scanComplaint(r.c.pool.QueryRow(ctx, `SELECT `+complaintColumns+` FROM attention.complaints WHERE institution_id = $1 AND id = $2`,
		institutionID, id))
	return c, notFound(err)
}

func (r *AttentionRepository) ComplaintsOfYear(ctx context.Context, institutionID string, year int) ([]domain.Complaint, error) {
	rows, err := r.c.pool.Query(ctx, `SELECT `+complaintColumns+` FROM attention.complaints WHERE institution_id = $1 AND year = $2 ORDER BY number`,
		institutionID, year)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Complaint, error) { return scanComplaint(row) })
}

func (r *AttentionRepository) AnswerComplaint(ctx context.Context, institutionID, id, response, userID string, audit domain.AuditEvent) (domain.Complaint, error) {
	var out domain.Complaint
	err := pgx.BeginFunc(ctx, r.c.pool, func(tx pgx.Tx) error {
		var err error
		out, err = scanComplaint(tx.QueryRow(ctx, `UPDATE attention.complaints SET status = 'answered', response = $3, answered_at = now(),
			answered_by = $4::uuid, answered_by_name = coalesce((SELECT full_name FROM iam.users WHERE id = $4::uuid), ''),
			response_mail_status = 'pending'
			WHERE institution_id = $1 AND id = $2 AND status = 'pending' RETURNING `+complaintColumns, institutionID, id, response, nilIfEmpty(userID)))
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if qerr := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM attention.complaints WHERE institution_id = $1 AND id = $2)`,
				institutionID, id).Scan(&exists); qerr != nil {
				return qerr
			}
			if exists {
				return domain.ErrComplaintAnswered
			}
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		audit.EntityID = out.ID
		return insertAudit(ctx, tx, audit)
	})
	return out, err
}

func (r *AttentionRepository) SetComplaintMail(ctx context.Context, id, status, errorCode string) error {
	_, err := r.c.pool.Exec(ctx, `UPDATE attention.complaints SET mail_status = $2::text, mail_error = $3::text, mail_attempts = mail_attempts + 1,
		mail_sent_at = CASE WHEN $2::text = 'sent' THEN now() ELSE mail_sent_at END WHERE id = $1`, id, status, errorCode)
	return err
}

func (r *AttentionRepository) SetComplaintResponseMail(ctx context.Context, id, status string) error {
	_, err := r.c.pool.Exec(ctx, `UPDATE attention.complaints SET response_mail_status = $2::text,
		response_mail_sent_at = CASE WHEN $2::text = 'sent' THEN now() ELSE response_mail_sent_at END WHERE id = $1 AND status = 'answered'`, id, status)
	return err
}

func (r *AttentionRepository) AttentionSummary(ctx context.Context, institutionID string, today, dueSoonUntil time.Time) (domain.AttentionSummary, error) {
	var s domain.AttentionSummary
	err := r.c.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM attention.contact_requests WHERE institution_id = $1 AND status = 'new'),
		(SELECT count(*) FROM attention.complaints WHERE institution_id = $1 AND status = 'pending'),
		(SELECT count(*) FROM attention.complaints WHERE institution_id = $1 AND status = 'pending' AND due_on BETWEEN $2 AND $3),
		(SELECT count(*) FROM attention.complaints WHERE institution_id = $1 AND status = 'pending' AND due_on < $2)`,
		institutionID, today, dueSoonUntil).Scan(&s.NewContactRequests, &s.PendingComplaints, &s.DueSoonComplaints, &s.OverdueComplaints)
	return s, err
}
