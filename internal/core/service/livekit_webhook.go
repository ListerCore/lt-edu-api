package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"api/internal/core/domain"
)

// ---------- LiveKit webhooks ----------
//
// LiveKit posts each webhook with an Authorization header holding an HS256 JWT signed with the API secret (issuer:
// the API key) whose "sha256" claim is the base64 SHA-256 of the raw body. The SDK is not a dependency of the API (the
// access token is signed by hand in LiveKitToken), so the check follows the same spec with the standard library

// liveWebhookLeeway tolerates clock drift between LiveKit and the API on nbf / exp
const liveWebhookLeeway = 60 * time.Second

// MaxLiveKitWebhookBytes caps a webhook body; LiveKit's events are a few KB
const MaxLiveKitWebhookBytes = 1 << 20

var errLiveKitPayload = errors.New("livekit webhook: malformed payload")

type liveWebhookClaims struct {
	Iss    string          `json:"iss"`
	Nbf    json.RawMessage `json:"nbf"`
	Exp    json.RawMessage `json:"exp"`
	SHA256 string          `json:"sha256"`
}

// VerifyLiveKitWebhook checks that authHeader is LiveKit's signature of body under c. Any failure is
// domain.ErrLiveKitSignature; there is no way to skip the check
func VerifyLiveKitWebhook(c LiveKitConfig, authHeader string, body []byte, now time.Time) error {
	token := strings.TrimSpace(authHeader)
	if rest, ok := strings.CutPrefix(token, "Bearer "); ok {
		token = strings.TrimSpace(rest)
	}
	parts := strings.Split(token, ".")
	if c.APIKey == "" || c.APISecret == "" || len(parts) != 3 {
		return domain.ErrLiveKitSignature
	}
	enc := base64.RawURLEncoding
	rawHeader, err := enc.DecodeString(parts[0])
	if err != nil {
		return domain.ErrLiveKitSignature
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(rawHeader, &header) != nil || header.Alg != "HS256" {
		return domain.ErrLiveKitSignature
	}
	sig, err := enc.DecodeString(parts[2])
	if err != nil {
		return domain.ErrLiveKitSignature
	}
	mac := hmac.New(sha256.New, []byte(c.APISecret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return domain.ErrLiveKitSignature
	}
	rawClaims, err := enc.DecodeString(parts[1])
	if err != nil {
		return domain.ErrLiveKitSignature
	}
	var claims liveWebhookClaims
	if json.Unmarshal(rawClaims, &claims) != nil || claims.Iss != c.APIKey {
		return domain.ErrLiveKitSignature
	}
	exp, okExp := jsonInt(claims.Exp)
	if !okExp || now.After(time.Unix(exp, 0).Add(liveWebhookLeeway)) {
		return domain.ErrLiveKitSignature
	}
	if nbf, ok := jsonInt(claims.Nbf); ok && now.Before(time.Unix(nbf, 0).Add(-liveWebhookLeeway)) {
		return domain.ErrLiveKitSignature
	}
	want, err := base64.StdEncoding.DecodeString(claims.SHA256)
	if err != nil || len(want) != sha256.Size {
		return domain.ErrLiveKitSignature
	}
	got := sha256.Sum256(body)
	if subtle.ConstantTimeCompare(want, got[:]) != 1 {
		return domain.ErrLiveKitSignature
	}
	return nil
}

// liveWebhookPayload is LiveKit's WebhookEvent as protojson writes it: int64 fields may come as strings
type liveWebhookPayload struct {
	ID        string          `json:"id"`
	Event     string          `json:"event"`
	CreatedAt json.RawMessage `json:"createdAt"`
	Room      *struct {
		SID  string `json:"sid"`
		Name string `json:"name"`
	} `json:"room"`
	Participant *struct {
		SID        string          `json:"sid"`
		Identity   string          `json:"identity"`
		JoinedAt   json.RawMessage `json:"joinedAt"`
		JoinedAtMs json.RawMessage `json:"joinedAtMs"`
	} `json:"participant"`
}

// ParseLiveKitEvent reads a verified webhook body
func ParseLiveKitEvent(body []byte) (domain.LiveKitEvent, error) {
	var p liveWebhookPayload
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(&p); err != nil || p.Event == "" {
		return domain.LiveKitEvent{}, errLiveKitPayload
	}
	ev := domain.LiveKitEvent{ID: p.ID, Event: p.Event}
	if sec, ok := jsonInt(p.CreatedAt); ok && sec > 0 {
		ev.CreatedAt = time.Unix(sec, 0)
	}
	if p.Room != nil {
		ev.RoomName, ev.RoomSID = p.Room.Name, p.Room.SID
	}
	if p.Participant != nil {
		ev.ParticipantSID, ev.Identity = p.Participant.SID, p.Participant.Identity
		if ms, ok := jsonInt(p.Participant.JoinedAtMs); ok && ms > 0 {
			ev.JoinedAt = time.UnixMilli(ms)
		} else if sec, ok := jsonInt(p.Participant.JoinedAt); ok && sec > 0 {
			ev.JoinedAt = time.Unix(sec, 0)
		}
	}
	return ev, nil
}

// jsonInt reads an integer written as a JSON number or as a string (protojson int64)
func jsonInt(raw json.RawMessage) (int64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false
	}
	s = strings.Trim(s, `"`)
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}

// ParseRoomName undoes RoomName: "<source>-<uuid>" with a known source
func ParseRoomName(room string) (source, id string, ok bool) {
	source, id, found := strings.Cut(room, "-")
	if !found {
		return "", "", false
	}
	switch source {
	case domain.SourceClass, domain.SourceTutoring, domain.SourcePsychology:
	default:
		return "", "", false
	}
	if !isUUID(id) {
		return "", "", false
	}
	return source, strings.ToLower(id), true
}

// isUUID accepts the canonical 8-4-4-4-12 hex form
func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
				return false
			}
		}
	}
	return true
}
