package handler

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"api/internal/core/domain"
	"api/internal/core/port"
	"api/internal/core/service"
)

// webhookRepo applies each event id once, like live.webhook_events
type webhookRepo struct {
	port.MeetingsRepository
	seen map[string]bool
	err  error
}

func (r *webhookRepo) ApplyLiveKitEvent(_ context.Context, ev domain.LiveRoomEvent) (string, error) {
	if r.err != nil {
		return "", r.err
	}
	if r.seen[ev.EventID] {
		return domain.WebhookDuplicate, nil
	}
	r.seen[ev.EventID] = true
	return domain.WebhookApplied, nil
}

func signWebhook(secret string, body []byte) string {
	sum := sha256.Sum256(body)
	now := time.Now()
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{"iss": "devkey", "nbf": now.Add(-time.Second).Unix(), "exp": now.Add(5 * time.Minute).Unix(),
		"sha256": base64.StdEncoding.EncodeToString(sum[:])})
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	return unsigned + "." + enc.EncodeToString(mac.Sum(nil))
}

func webhookApp(cfg service.LiveKitConfig, repo *webhookRepo) *fiber.App {
	meetings := service.NewMeetingService(repo, nil, service.NewClassroomService(nil, nil, nil, nil), service.NewWellbeingService(nil, nil), cfg)
	app := fiber.New()
	app.Post("/api/v1/webhooks/livekit", NewLiveKitWebhookHandler(meetings, zerolog.Nop()).Receive)
	return app
}

func TestLiveKitWebhookHandler(t *testing.T) {
	cfg := service.LiveKitConfig{URL: "wss://live.test", APIKey: "devkey", APISecret: "secret"}
	body := []byte(`{"event":"participant_joined","room":{"sid":"RM_1","name":"class-0193d0c0-1111-7000-8000-00000000aaaa"},` +
		`"participant":{"sid":"PA_1","identity":"0193d0c0-2222-7000-8000-00000000bbbb","joinedAt":"1795640460"},"id":"EV_1"}`)
	post := func(app *fiber.App, auth string, b []byte) (int, string) {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/webhooks/livekit", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/webhook+json")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		out, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(out)
	}

	repo := &webhookRepo{seen: map[string]bool{}}
	app := webhookApp(cfg, repo)
	if code, out := post(app, signWebhook("secret", body), body); code != 200 || !strings.Contains(out, `"ok"`) {
		t.Fatalf("valid = %d %s", code, out)
	}
	if code, out := post(app, signWebhook("secret", body), body); code != 200 || !strings.Contains(out, `"duplicate"`) {
		t.Fatalf("resent = %d %s", code, out)
	}
	if code, out := post(app, "", body); code != 401 || !strings.Contains(out, "invalid_signature") {
		t.Fatalf("no header = %d %s", code, out)
	}
	if code, _ := post(app, signWebhook("other", body), body); code != 401 {
		t.Fatalf("other secret = %d", code)
	}
	altered := bytes.Replace(body, []byte("PA_1"), []byte("PA_2"), 1)
	if code, _ := post(app, signWebhook("secret", body), altered); code != 401 {
		t.Fatalf("altered body = %d", code)
	}
	garbage := []byte(`not json`)
	if code, _ := post(app, signWebhook("secret", garbage), garbage); code != 400 {
		t.Fatalf("signed garbage = %d", code)
	}
	track := []byte(`{"event":"track_published","room":{"name":"class-x"},"id":"EV_2"}`)
	if code, out := post(app, signWebhook("secret", track), track); code != 200 || !strings.Contains(out, `"ignored"`) {
		t.Fatalf("track event = %d %s", code, out)
	}
	big := bytes.Repeat([]byte("a"), service.MaxLiveKitWebhookBytes+1)
	if code, _ := post(app, signWebhook("secret", big), big); code != 413 {
		t.Fatalf("large body = %d", code)
	}

	if code, out := post(webhookApp(service.LiveKitConfig{}, &webhookRepo{seen: map[string]bool{}}), signWebhook("secret", body), body); code != 503 || !strings.Contains(out, "live_not_configured") {
		t.Fatalf("not configured = %d %s", code, out)
	}
	failing := &webhookRepo{seen: map[string]bool{}, err: errors.New("db down")}
	if code, _ := post(webhookApp(cfg, failing), signWebhook("secret", body), body); code != 500 {
		t.Fatalf("database failure = %d", code)
	}
}
