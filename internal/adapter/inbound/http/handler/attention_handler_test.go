package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"api/internal/core/domain"
	"api/internal/core/port"
	"api/internal/core/service"
)

// Contract tests: testdata/*.json are the bodies lt-edu-app's server actions send (toPayload in
// features/public/contact/hooks/use-create-contact-request.ts and buildPayload in
// features/public/legal/hooks/use-create-complaint.ts, plus institution_slug added by the actions). If a field is
// renamed on either side, these fail

type stubCaptcha struct{}

func (stubCaptcha) Verify(_ context.Context, token, _ string) error {
	if token != "ok" {
		return domain.ErrCaptchaFailed
	}
	return nil
}

type stubMailer struct{}

func (stubMailer) Send(context.Context, port.Mail) error { return nil }

type stubRepo struct {
	port.AttentionRepository
	mu        sync.Mutex
	contacts  []domain.ContactRequest
	complaint []domain.Complaint
}

func (r *stubRepo) InstitutionBySlug(_ context.Context, slug string) (domain.Institution, error) {
	if slug != "inst-a" {
		return domain.Institution{}, domain.ErrNotFound
	}
	return domain.Institution{ID: "00000000-0000-7000-8000-00000000000a", Slug: slug, Name: "CEBA A"}, nil
}

func (r *stubRepo) Provider(context.Context, string) (string, string, error) {
	return "CEBA A", "Lima", nil
}

func (r *stubRepo) NonWorkingDays(context.Context, time.Time, time.Time) (map[string]bool, error) {
	return map[string]bool{}, nil
}

func (r *stubRepo) CreateContactRequest(_ context.Context, c domain.ContactRequest, _ domain.AuditEvent) (domain.ContactRequest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c.ID = "00000000-0000-7000-8000-0000000000c1"
	r.contacts = append(r.contacts, c)
	return c, nil
}

func (r *stubRepo) SetContactMail(context.Context, string, string, string) error   { return nil }
func (r *stubRepo) SetComplaintMail(context.Context, string, string, string) error { return nil }

func (r *stubRepo) FileComplaint(_ context.Context, c domain.Complaint, _ func(domain.Complaint) domain.AuditEvent) (domain.Complaint, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c.ID, c.Year, c.Number = "00000000-0000-7000-8000-0000000000d1", c.FiledAt.In(domain.Lima).Year(), 1
	c.Code = domain.ComplaintCode(c.Year, 1)
	r.complaint = append(r.complaint, c)
	return c, nil
}

func newAttentionApp() (*fiber.App, *stubRepo) {
	repo := &stubRepo{}
	svc := service.NewAttentionService(repo, stubCaptcha{}, stubMailer{}, nil, nil, zerolog.Nop())
	h := NewAttentionHandler(svc, zerolog.Nop())
	app := fiber.New()
	app.Post("/api/v1/contact-requests", h.CreateContactRequest)
	app.Post("/api/v1/complaints", h.CreateComplaint)
	return app, repo
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "{{NOW}}", time.Now().UTC().Format(time.RFC3339))
}

func post(t *testing.T, app *fiber.App, path, body, captcha string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if captcha != "" {
		req.Header.Set("X-Captcha-Token", captcha)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s answered %d with a body that is not JSON: %q", path, res.StatusCode, raw)
	}
	return res.StatusCode, out
}

func TestContactRequestContract(t *testing.T) {
	app, repo := newAttentionApp()
	status, body := post(t, app, "/api/v1/contact-requests", fixture(t, "contact_request.json"), "ok")
	if status != fiber.StatusCreated || body["id"] == "" {
		t.Fatalf("%d %v", status, body)
	}
	got := repo.contacts[0]
	if got.FullName != "María Quispe Huamán" || got.Relation != "guardian" || got.Topic != "admission" || got.Phone != "+51987654321" ||
		got.Interest != "" || got.ConsentAt.IsZero() {
		t.Fatalf("fields not bound: %+v", got)
	}
}

func TestComplaintContract(t *testing.T) {
	app, repo := newAttentionApp()
	status, body := post(t, app, "/api/v1/complaints", fixture(t, "complaint.json"), "ok")
	if status != fiber.StatusCreated {
		t.Fatalf("%d %v", status, body)
	}
	for _, key := range []string{"id", "code", "filed_at", "due_on"} {
		if s, _ := body[key].(string); s == "" {
			t.Errorf("response without %s: %v", key, body)
		}
	}
	if !strings.HasPrefix(body["code"].(string), "LR-") {
		t.Fatalf("code %v", body["code"])
	}
	got := repo.complaint[0]
	if got.DocumentType != "dni" || got.DocumentNumber != "12345678" || got.Kind != "claim" || got.GuardianName != "" || got.AmountCents == nil ||
		*got.AmountCents != 35050 || got.ServiceDescription == "" || got.Request == "" {
		t.Fatalf("fields not bound: %+v", got)
	}
}

// Every failure is JSON {"error": {code, message, fields?}}, which lt-edu-app/lib/api/server.ts reads
func TestAttentionErrorsAreJSON(t *testing.T) {
	app, _ := newAttentionApp()
	cases := []struct {
		name, path, body, captcha string
		status                    int
		code                      string
	}{
		{"no captcha", "/api/v1/contact-requests", fixture(t, "contact_request.json"), "", fiber.StatusUnprocessableEntity, "captcha_failed"},
		{"bad captcha", "/api/v1/complaints", fixture(t, "complaint.json"), "forged", fiber.StatusUnprocessableEntity, "captcha_failed"},
		{"bad json", "/api/v1/complaints", "{", "ok", fiber.StatusUnprocessableEntity, "invalid_body"},
		{"validation", "/api/v1/contact-requests", `{"institution_slug":"inst-a"}`, "ok", fiber.StatusUnprocessableEntity, "validation"},
		{"unknown institution", "/api/v1/contact-requests", strings.Replace(fixture(t, "contact_request.json"), "inst-a", "otra", 1), "ok",
			fiber.StatusNotFound, "institution_not_found"},
	}
	for _, c := range cases {
		status, body := post(t, app, c.path, c.body, c.captcha)
		e, _ := body["error"].(map[string]any)
		if status != c.status || e == nil || e["code"] != c.code || e["message"] == "" {
			t.Errorf("%s: %d %v", c.name, status, body)
		}
	}
}
