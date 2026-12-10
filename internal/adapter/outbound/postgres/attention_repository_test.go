package postgres

import (
	"context"
	"errors"
	"os"
	"sort"
	"sync"
	"testing"
	"time"

	"api/internal/core/domain"
)

// Runs against a migrated database only: LTEDU_TEST_DATABASE_URL=postgres://... go test ./internal/adapter/outbound/postgres/
//
// Complaint sheets cannot be deleted (trigger) and keep their institution (ON DELETE RESTRICT), so the cleanup
// purges them with triggers off (session_replication_role = replica), which needs a superuser: fine for a test
// database, impossible for the application role
func attentionTestDB(t *testing.T) (*Client, context.Context, func(slug string) string) {
	t.Helper()
	dsn := os.Getenv("LTEDU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("LTEDU_TEST_DATABASE_URL not set")
	}
	c, err := New(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	ctx := context.Background()
	var slugs []string
	purgeOne := func(slug string) {
		{
			tx, err := c.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{
				`SET LOCAL session_replication_role = replica`,
				`DELETE FROM attention.complaints WHERE institution_id = (SELECT id FROM iam.institutions WHERE slug = $1)`,
				`DELETE FROM attention.complaint_counters WHERE institution_id = (SELECT id FROM iam.institutions WHERE slug = $1)`,
				`SET LOCAL session_replication_role = origin`,
				`DELETE FROM iam.institutions WHERE slug = $1`,
			} {
				var err error
				if q[0] == 'S' {
					_, err = tx.Exec(ctx, q)
				} else {
					_, err = tx.Exec(ctx, q, slug)
				}
				if err != nil {
					_ = tx.Rollback(ctx)
					t.Fatalf("cleanup %s: %v", slug, err)
				}
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() {
		for _, slug := range slugs {
			purgeOne(slug)
		}
	})
	institution := func(slug string) string {
		slugs = append(slugs, slug)
		purgeOne(slug)
		var id string
		if err := c.pool.QueryRow(ctx, `INSERT INTO iam.institutions (slug, name, kind) VALUES ($1, $1, 'eba') RETURNING id`, slug).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	return c, ctx, institution
}

func sheet(institutionID string, filed time.Time) domain.Complaint {
	amount := int64(35050)
	return domain.Complaint{InstitutionID: institutionID, ProviderName: "CEBA Repo", ProviderAddress: "Lima", FullName: "JUAN PEREZ",
		DocumentType: "dni", DocumentNumber: "12345678", Address: "AV. LIMA 123", Phone: "987654321", Email: "juan@correo.com",
		ServiceDescription: "Matrícula", AmountCents: &amount, Kind: "claim", Detail: "Detalle del reclamo suficiente.", Request: "Solución",
		AcceptedAt: filed, FiledAt: filed, DueOn: domain.CivilDate(filed).AddDate(0, 0, 21), ClientIP: "190.1.2.3", UserAgent: "test"}
}

func auditOf(c domain.Complaint) domain.AuditEvent {
	return domain.AuditEvent{InstitutionID: c.InstitutionID, UserName: "Formulario público", Module: "complaints", Action: "create",
		Entity: "complaint", EntityID: c.ID, Summary: "Registró la hoja " + c.Code}
}

// 50 sheets filed at once get the numbers 1..50: no gaps, no duplicates; another institution keeps its own book
func TestComplaintNumbersUnderConcurrency(t *testing.T) {
	c, ctx, institution := attentionTestDB(t)
	instA, instB := institution("repo-test-attention-a"), institution("repo-test-attention-b")
	repo := NewAttentionRepository(c)
	filed := time.Date(2026, 12, 7, 12, 0, 0, 0, domain.Lima)

	const n = 50
	var wg sync.WaitGroup
	numbers := make([]int, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			out, err := repo.FileComplaint(ctx, sheet(instA, filed), auditOf)
			numbers[i], errs[i] = out.Number, err
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Ints(numbers)
	for i, got := range numbers {
		if got != i+1 {
			t.Fatalf("numbers %v", numbers)
		}
	}
	b, err := repo.FileComplaint(ctx, sheet(instB, filed), auditOf)
	if err != nil || b.Code != "LR-2026-00001" {
		t.Fatalf("institution B: %s %v", b.Code, err)
	}
	// A new year starts again at 1
	next, err := repo.FileComplaint(ctx, sheet(instA, time.Date(2027, 1, 4, 9, 0, 0, 0, domain.Lima)), auditOf)
	if err != nil || next.Code != "LR-2027-00001" {
		t.Fatalf("2027: %s %v", next.Code, err)
	}
	// One audit event per sheet, written in the same transaction
	var events int
	_ = c.pool.QueryRow(ctx, `SELECT count(*) FROM audit.events WHERE institution_id = $1 AND module = 'complaints'`, instA).Scan(&events)
	if events != n+1 {
		t.Fatalf("audit events %d", events)
	}
}

// A sheet whose transaction fails gives its number back: the next one takes it
func TestComplaintRollbackLeavesNoGap(t *testing.T) {
	c, ctx, institution := attentionTestDB(t)
	inst := institution("repo-test-attention-gap")
	repo := NewAttentionRepository(c)
	filed := time.Date(2026, 6, 1, 9, 0, 0, 0, domain.Lima)
	if _, err := repo.FileComplaint(ctx, sheet(inst, filed), auditOf); err != nil {
		t.Fatal(err)
	}
	// The audit insert breaks its CHECK (module format): the whole transaction rolls back
	broken := func(x domain.Complaint) domain.AuditEvent { e := auditOf(x); e.Module = "NO VALE"; return e }
	if _, err := repo.FileComplaint(ctx, sheet(inst, filed), broken); err == nil {
		t.Fatal("broken audit was accepted")
	}
	next, err := repo.FileComplaint(ctx, sheet(inst, filed), auditOf)
	if err != nil || next.Number != 2 {
		t.Fatalf("after rollback: %d %v", next.Number, err)
	}
	var sheets int
	_ = c.pool.QueryRow(ctx, `SELECT count(*) FROM attention.complaints WHERE institution_id = $1`, inst).Scan(&sheets)
	if sheets != 2 {
		t.Fatalf("sheets %d", sheets)
	}
}

func TestComplaintImmutabilityAndAnswer(t *testing.T) {
	c, ctx, institution := attentionTestDB(t)
	inst := institution("repo-test-attention-guard")
	other := institution("repo-test-attention-guard-b")
	repo := NewAttentionRepository(c)
	filed := time.Date(2026, 12, 7, 12, 0, 0, 0, domain.Lima)
	s, err := repo.FileComplaint(ctx, sheet(inst, filed), auditOf)
	if err != nil {
		t.Fatal(err)
	}
	got, err := repo.Complaint(ctx, inst, s.ID)
	if err != nil || got.Code != "LR-2026-00001" || *got.AmountCents != 35050 || got.ClientIP != "190.1.2.3" || got.Status != "pending" ||
		got.DueOn.Format(time.DateOnly) != "2026-12-28" {
		t.Fatalf("read back %+v %v", got, err)
	}
	// Isolation: the other institution does not see it, cannot answer it
	if _, err := repo.Complaint(ctx, other, s.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other institution read: %v", err)
	}
	if _, err := repo.AnswerComplaint(ctx, other, s.ID, "Respuesta indebida de otra institución", "", auditOf(s)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other institution answer: %v", err)
	}
	// The consumer's data never changes, and a sheet is never deleted
	if _, err := c.pool.Exec(ctx, `UPDATE attention.complaints SET detail = 'cambiado por alguien' WHERE id = $1`, s.ID); err == nil {
		t.Fatal("detail was edited")
	}
	if _, err := c.pool.Exec(ctx, `DELETE FROM attention.complaints WHERE id = $1`, s.ID); err == nil {
		t.Fatal("sheet was deleted")
	}
	// Mail states may change
	if err := repo.SetComplaintMail(ctx, s.ID, domain.MailFailed, "smtp_error"); err != nil {
		t.Fatal(err)
	}

	// The answer, once
	var userID string
	if err := c.pool.QueryRow(ctx, `INSERT INTO iam.users (email, full_name) VALUES ('repo-attention-answer@test.local', 'Carmen Flores')
		ON CONFLICT (email) DO UPDATE SET full_name = EXCLUDED.full_name RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	var otherUserID string
	if err := c.pool.QueryRow(ctx, `INSERT INTO iam.users (email, full_name) VALUES ('repo-attention-other@test.local', 'Otra Persona')
		ON CONFLICT (email) DO UPDATE SET full_name = EXCLUDED.full_name RETURNING id`).Scan(&otherUserID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = c.pool.Exec(ctx, `DELETE FROM iam.users WHERE id IN ($1, $2)`, userID, otherUserID) })
	ans, err := repo.AnswerComplaint(ctx, inst, s.ID, "Se entregó la constancia en secretaría.", userID,
		// Without user_id: audit.events (0026) is append-only, so its ON DELETE SET NULL forbids removing an account
		// that has events (a limitation of 0026, outside this change); this test removes the account below
		domain.AuditEvent{InstitutionID: inst, UserName: "Carmen Flores", Role: "secretary", Module: "complaints", Action: "update", Entity: "complaint", Summary: "Respondió"})
	if err != nil || ans.Status != "answered" || ans.AnsweredByName != "Carmen Flores" || ans.AnsweredAt == nil || ans.ResponseMailStatus != "pending" {
		t.Fatalf("answer %+v %v", ans, err)
	}
	if _, err := repo.AnswerComplaint(ctx, inst, s.ID, "Una segunda respuesta posterior", userID, auditOf(s)); !errors.Is(err, domain.ErrComplaintAnswered) {
		t.Fatalf("second answer: %v", err)
	}
	for _, q := range []string{
		`UPDATE attention.complaints SET response = 'otra respuesta distinta' WHERE id = $1`,
		`UPDATE attention.complaints SET status = 'pending', response = NULL, answered_at = NULL, answered_by = NULL, answered_by_name = NULL WHERE id = $1`,
		`UPDATE attention.complaints SET answered_at = answered_at + interval '1 day' WHERE id = $1`,
		`UPDATE attention.complaints SET answered_by_name = 'Otra persona' WHERE id = $1`,
	} {
		if _, err := c.pool.Exec(ctx, q, s.ID); err == nil {
			t.Fatalf("answered sheet changed by: %s", q)
		}
	}
	// answered_by cannot be pointed at someone else either
	if _, err := c.pool.Exec(ctx, `UPDATE attention.complaints SET answered_by = $2 WHERE id = $1`, s.ID, otherUserID); err == nil {
		t.Fatal("answered_by reassigned")
	}
	if err := repo.SetComplaintResponseMail(ctx, s.ID, domain.MailSent); err != nil {
		t.Fatal(err)
	}

	// The only change allowed on an answered sheet: answered_by goes NULL when the account is removed (ON DELETE SET
	// NULL), and answered_by_name keeps who answered
	if _, err := c.pool.Exec(ctx, `DELETE FROM iam.users WHERE id = $1`, userID); err != nil {
		t.Fatalf("removing the account that answered: %v", err)
	}
	after, err := repo.Complaint(ctx, inst, s.ID)
	if err != nil || after.Status != "answered" || after.AnsweredByName != "Carmen Flores" || after.Response != ans.Response ||
		!after.AnsweredAt.Equal(*ans.AnsweredAt) || after.ResponseMailStatus != "sent" {
		t.Fatalf("after account removal %+v %v", after, err)
	}
	var answeredBy *string
	_ = c.pool.QueryRow(ctx, `SELECT answered_by::text FROM attention.complaints WHERE id = $1`, s.ID).Scan(&answeredBy)
	if answeredBy != nil {
		t.Fatalf("answered_by = %v", *answeredBy)
	}
}

func TestContactRequestsRepository(t *testing.T) {
	c, ctx, institution := attentionTestDB(t)
	inst, other := institution("repo-test-attention-contact"), institution("repo-test-attention-contact-b")
	repo := NewAttentionRepository(c)
	audit := domain.AuditEvent{InstitutionID: inst, UserName: "Formulario público", Module: "contact", Action: "create", Entity: "contact_request", Summary: "Recibió"}
	var ids []string
	for i := 0; i < 3; i++ {
		r, err := repo.CreateContactRequest(ctx, domain.ContactRequest{InstitutionID: inst, FullName: "María Quispe", Relation: "guardian",
			Email: "maria@correo.com", Topic: "admission", Message: "Consulta de matrícula número", ConsentAt: time.Now(), ClientIP: "bad-ip"}, audit)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
	}
	list, err := repo.ContactRequests(ctx, inst, domain.ContactFilter{Limit: 2})
	if err != nil || len(list) != 2 || list[0].ID != ids[2] || list[0].Status != "new" || list[0].MailStatus != "pending" || list[0].ClientIP != "" {
		t.Fatalf("list %+v %v", list, err)
	}
	page2, _ := repo.ContactRequests(ctx, inst, domain.ContactFilter{BeforeAt: &list[1].CreatedAt, BeforeID: list[1].ID, Limit: 10})
	if len(page2) != 1 || page2[0].ID != ids[0] {
		t.Fatalf("page 2 %+v", page2)
	}
	if none, _ := repo.ContactRequests(ctx, other, domain.ContactFilter{Limit: 10}); len(none) != 0 {
		t.Fatalf("other institution sees %d", len(none))
	}
	if _, err := repo.SetContactStatus(ctx, other, ids[0], "archived", "", ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other institution status: %v", err)
	}
	r, err := repo.SetContactStatus(ctx, inst, ids[0], "answered", "Se llamó por teléfono", "")
	if err != nil || r.Status != "answered" || r.StatusNote != "Se llamó por teléfono" || r.HandledAt == nil {
		t.Fatalf("status %+v %v", r, err)
	}
	if answered, _ := repo.ContactRequests(ctx, inst, domain.ContactFilter{Status: "answered", Limit: 10}); len(answered) != 1 {
		t.Fatalf("status filter %d", len(answered))
	}
	if err := repo.SetContactMail(ctx, ids[0], domain.MailSent, ""); err != nil {
		t.Fatal(err)
	}
	var events int
	_ = c.pool.QueryRow(ctx, `SELECT count(*) FROM audit.events WHERE institution_id = $1 AND module = 'contact'`, inst).Scan(&events)
	if events != 3 {
		t.Fatalf("audit events %d", events)
	}
}

func TestNonWorkingDaysAndSummary(t *testing.T) {
	c, ctx, institution := attentionTestDB(t)
	inst := institution("repo-test-attention-summary")
	repo := NewAttentionRepository(c)
	days, err := repo.NonWorkingDays(ctx, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC))
	if err != nil || len(days) != 32 || !days["2026-04-02"] || !days["2027-12-09"] {
		t.Fatalf("days %d %v", len(days), err)
	}
	filed := time.Date(2026, 12, 7, 12, 0, 0, 0, domain.Lima)
	overdue := sheet(inst, filed)
	overdue.FiledAt, overdue.AcceptedAt = filed.AddDate(0, -1, 0), filed.AddDate(0, -1, 0)
	overdue.DueOn = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if _, err := repo.FileComplaint(ctx, overdue, auditOf); err != nil {
		t.Fatal(err)
	}
	soon := sheet(inst, filed)
	soon.FiledAt, soon.AcceptedAt = filed.AddDate(0, 0, -20), filed.AddDate(0, 0, -20)
	soon.DueOn = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	if _, err := repo.FileComplaint(ctx, soon, auditOf); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FileComplaint(ctx, sheet(inst, filed), auditOf); err != nil {
		t.Fatal(err)
	}
	today := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	sum, err := repo.AttentionSummary(ctx, inst, today, until)
	if err != nil || sum.PendingComplaints != 3 || sum.OverdueComplaints != 1 || sum.DueSoonComplaints != 1 {
		t.Fatalf("summary %+v %v", sum, err)
	}
	for due, want := range map[string]int{domain.DueOverdue: 1, domain.DueSoon: 1, domain.DueOpen: 3, domain.DueAny: 3} {
		list, err := repo.Complaints(ctx, inst, domain.ComplaintFilter{Due: due, Today: today, DueSoonUntil: until, Limit: 10})
		if err != nil || len(list) != want {
			t.Errorf("due %s: %d %v", due, len(list), err)
		}
	}
	book, err := repo.ComplaintsOfYear(ctx, inst, 2026)
	if err != nil || len(book) != 3 || book[0].Number != 1 {
		t.Fatalf("book %d %v", len(book), err)
	}
}
