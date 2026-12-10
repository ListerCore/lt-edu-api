package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"api/internal/core/domain"
	"api/internal/core/port"
)

// signLiveKitWebhook signs body the way LiveKit Server does (HS256 JWT, issuer the API key, sha256 claim of the body)
func signLiveKitWebhook(t *testing.T, key, secret string, body []byte, alg string, now time.Time) string {
	t.Helper()
	sum := sha256.Sum256(body)
	header, _ := json.Marshal(map[string]string{"alg": alg, "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{"iss": key, "nbf": now.Add(-time.Second).Unix(), "exp": now.Add(10 * time.Minute).Unix(),
		"sha256": base64.StdEncoding.EncodeToString(sum[:]), "video": map[string]any{}})
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	return unsigned + "." + enc.EncodeToString(mac.Sum(nil))
}

const (
	testItem = "0193d0c0-1111-7000-8000-00000000aaaa"
	testUser = "0193d0c0-2222-7000-8000-00000000bbbb"
)

// protojson as LiveKit sends it: int64 as strings
var testJoinedBody = []byte(`{"event":"participant_joined","room":{"sid":"RM_1","name":"class-` + testItem + `"},` +
	`"participant":{"sid":"PA_1","identity":"` + testUser + `","joinedAt":"1795640460","joinedAtMs":"1795640460123"},` +
	`"id":"EV_1","createdAt":"1795640461"}`)

func TestVerifyLiveKitWebhook(t *testing.T) {
	cfg := LiveKitConfig{URL: "wss://live.test", APIKey: "devkey", APISecret: "secret"}
	now := time.Unix(1795640461, 0)
	body := testJoinedBody
	good := signLiveKitWebhook(t, "devkey", "secret", body, "HS256", now)
	tampered := append([]byte{}, body...)
	tampered[len(tampered)-3] = '9'
	noneAlg := signLiveKitWebhook(t, "devkey", "secret", body, "none", now)
	cases := []struct {
		name   string
		header string
		body   []byte
		at     time.Time
		ok     bool
	}{
		{"valid", good, body, now, true},
		{"valid with Bearer", "Bearer " + good, body, now, true},
		{"missing header", "", body, now, false},
		{"other secret", signLiveKitWebhook(t, "devkey", "other", body, "HS256", now), body, now, false},
		{"other issuer", signLiveKitWebhook(t, "otherkey", "secret", body, "HS256", now), body, now, false},
		{"body altered after signing", good, tampered, now, false},
		{"alg none", noneAlg, body, now, false},
		{"alg HS512 label", signLiveKitWebhook(t, "devkey", "secret", body, "HS512", now), body, now, false},
		{"two parts", "a.b", body, now, false},
		{"bad base64", "@@.@@.@@", body, now, false},
		{"expired", good, body, now.Add(12 * time.Minute), false},
		{"inside the exp leeway", good, body, now.Add(10*time.Minute + 30*time.Second), true},
		{"not yet valid", good, body, now.Add(-5 * time.Minute), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := VerifyLiveKitWebhook(cfg, c.header, c.body, c.at)
			if c.ok && err != nil {
				t.Fatalf("want ok, got %v", err)
			}
			if !c.ok && !errors.Is(err, domain.ErrLiveKitSignature) {
				t.Fatalf("want invalid signature, got %v", err)
			}
		})
	}
}

func TestParseLiveKitEvent(t *testing.T) {
	ev, err := ParseLiveKitEvent(testJoinedBody)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != "EV_1" || ev.Event != "participant_joined" || ev.RoomSID != "RM_1" || ev.ParticipantSID != "PA_1" || ev.Identity != testUser {
		t.Fatalf("event = %+v", ev)
	}
	if !ev.CreatedAt.Equal(time.Unix(1795640461, 0)) || !ev.JoinedAt.Equal(time.UnixMilli(1795640460123)) {
		t.Fatalf("times = %v %v", ev.CreatedAt, ev.JoinedAt)
	}
	// Numbers instead of strings, and joinedAt without joinedAtMs
	ev, err = ParseLiveKitEvent([]byte(`{"event":"participant_left","createdAt":1795640500,"participant":{"sid":"PA_1","identity":"u","joinedAt":1795640460}}`))
	if err != nil || !ev.CreatedAt.Equal(time.Unix(1795640500, 0)) || !ev.JoinedAt.Equal(time.Unix(1795640460, 0)) {
		t.Fatalf("numeric event = %+v, %v", ev, err)
	}
	for _, bad := range []string{``, `{}`, `[1]`, `{"event":`} {
		if _, err := ParseLiveKitEvent([]byte(bad)); err == nil {
			t.Fatalf("%q parsed", bad)
		}
	}
}

func TestParseRoomName(t *testing.T) {
	cases := []struct {
		room, source, id string
		ok               bool
	}{
		{"class-" + testItem, "class", testItem, true},
		{"tutoring-" + testItem, "tutoring", testItem, true},
		{"psychology-0193D0C0-1111-7000-8000-00000000AAAA", "psychology", testItem, true},
		{"foo-" + testItem, "", "", false},
		{"class-xyz", "", "", false},
		{"class", "", "", false},
		{"class-" + testItem + "-x", "", "", false},
	}
	for _, c := range cases {
		source, id, ok := ParseRoomName(c.room)
		if ok != c.ok || source != c.source || id != c.id {
			t.Fatalf("%s = %q %q %v", c.room, source, id, ok)
		}
	}
	if s, id, ok := ParseRoomName(RoomName("class", testItem)); !ok || s != "class" || id != testItem {
		t.Fatal("RoomName does not round-trip")
	}
}

// fakeMeetingsRepo keeps the last LiveKit event and answers Joins with canned rows
type fakeMeetingsRepo struct {
	port.MeetingsRepository
	events []domain.LiveRoomEvent
	joins  []domain.LiveJoin
	result string
	err    error
}

func (f *fakeMeetingsRepo) ApplyLiveKitEvent(_ context.Context, ev domain.LiveRoomEvent) (string, error) {
	f.events = append(f.events, ev)
	if f.result == "" {
		return domain.WebhookApplied, f.err
	}
	return f.result, f.err
}

func (f *fakeMeetingsRepo) Joins(context.Context, string, string, string, time.Time, time.Time, time.Duration) ([]domain.LiveJoin, error) {
	return f.joins, nil
}

func TestHandleLiveKitWebhook(t *testing.T) {
	now := time.Unix(1795640461, 0)
	cfg := LiveKitConfig{URL: "wss://live.test", APIKey: "devkey", APISecret: "secret"}
	newSvc := func(c LiveKitConfig) (*MeetingService, *fakeMeetingsRepo) {
		repo := &fakeMeetingsRepo{}
		return &MeetingService{repo: repo, livekit: c, now: func() time.Time { return now }}, repo
	}
	send := func(s *MeetingService, body []byte) (string, error) {
		return s.HandleLiveKitWebhook(context.Background(), signLiveKitWebhook(t, "devkey", "secret", body, "HS256", now), body)
	}

	t.Run("not configured", func(t *testing.T) {
		s, _ := newSvc(LiveKitConfig{})
		if _, err := send(s, testJoinedBody); !errors.Is(err, domain.ErrLiveNotConfigured) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("joined maps room, identity and times", func(t *testing.T) {
		s, repo := newSvc(cfg)
		status, err := send(s, testJoinedBody)
		if err != nil || status != domain.WebhookApplied || len(repo.events) != 1 {
			t.Fatalf("status %q, err %v, events %d", status, err, len(repo.events))
		}
		ev := repo.events[0]
		if ev.Source != "class" || ev.SourceID != testItem || ev.UserID != testUser || ev.ParticipantSID != "PA_1" || ev.EventID != "EV_1" ||
			!ev.At.Equal(time.Unix(1795640461, 0)) || !ev.JoinedAt.Equal(time.UnixMilli(1795640460123)) {
			t.Fatalf("event = %+v", ev)
		}
	})
	t.Run("bad signature never reaches the repository", func(t *testing.T) {
		s, repo := newSvc(cfg)
		_, err := s.HandleLiveKitWebhook(context.Background(), signLiveKitWebhook(t, "devkey", "nope", testJoinedBody, "HS256", now), testJoinedBody)
		if !errors.Is(err, domain.ErrLiveKitSignature) || len(repo.events) != 0 {
			t.Fatalf("err %v, events %d", err, len(repo.events))
		}
	})
	t.Run("signed garbage", func(t *testing.T) {
		s, _ := newSvc(cfg)
		if _, err := send(s, []byte(`not json`)); !errors.Is(err, domain.ErrLiveKitPayload) {
			t.Fatalf("err = %v", err)
		}
	})
	ignored := map[string]string{
		"track event":       `{"event":"track_published","room":{"name":"class-` + testItem + `"},"id":"EV_2"}`,
		"foreign room":      `{"event":"participant_joined","room":{"name":"lobby"},"participant":{"sid":"PA","identity":"` + testUser + `"},"id":"EV_3"}`,
		"identity not uuid": `{"event":"participant_joined","room":{"name":"class-` + testItem + `"},"participant":{"sid":"PA","identity":"agent-1"},"id":"EV_4"}`,
		"no participant":    `{"event":"participant_left","room":{"name":"class-` + testItem + `"},"id":"EV_5"}`,
	}
	for name, body := range ignored {
		t.Run(name, func(t *testing.T) {
			s, repo := newSvc(cfg)
			status, err := send(s, []byte(body))
			if err != nil || status != domain.WebhookIgnored || len(repo.events) != 0 {
				t.Fatalf("status %q, err %v, events %d", status, err, len(repo.events))
			}
		})
	}
	t.Run("room finished and clocks ahead", func(t *testing.T) {
		s, repo := newSvc(cfg)
		body := []byte(`{"event":"room_finished","room":{"sid":"RM_1","name":"tutoring-` + testItem + `"},"id":"EV_6","createdAt":"1895640461"}`)
		if status, err := send(s, body); err != nil || status != domain.WebhookApplied {
			t.Fatalf("status %q, err %v", status, err)
		}
		if ev := repo.events[0]; ev.Source != "tutoring" || ev.RoomSID != "RM_1" || ev.UserID != "" || !ev.At.Equal(now) {
			t.Fatalf("event = %+v", ev)
		}
	})
	t.Run("aborted connection without joinedAt", func(t *testing.T) {
		s, repo := newSvc(cfg)
		body := []byte(`{"event":"participant_connection_aborted","room":{"name":"class-` + testItem + `"},"participant":{"sid":"PA_9","identity":"` + testUser + `"},"id":"EV_7","createdAt":"1795640400"}`)
		if status, err := send(s, body); err != nil || status != domain.WebhookApplied {
			t.Fatalf("status %q, err %v", status, err)
		}
		if ev := repo.events[0]; !ev.JoinedAt.Equal(ev.At) || !ev.At.Equal(time.Unix(1795640400, 0)) {
			t.Fatalf("event = %+v", ev)
		}
	})
}

func TestAttendanceKind(t *testing.T) {
	repo := &fakeMeetingsRepo{joins: []domain.LiveJoin{{UserID: "a", Joins: 1}, {UserID: "b", Joins: 2, Connections: 3, VerifiedSeconds: 2520}}}
	s := &MeetingService{repo: repo, now: time.Now}
	// Attendance itself needs a session target; the kind is set after the repository answers
	list, err := s.attendanceOf(context.Background(), domain.LiveTarget{IsHost: true, DurationMin: 60})
	if err != nil {
		t.Fatal(err)
	}
	if list[0].Kind != domain.AttendanceLinkClick || list[1].Kind != domain.AttendanceVerified {
		t.Fatalf("kinds = %q %q", list[0].Kind, list[1].Kind)
	}
}
