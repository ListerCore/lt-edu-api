package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"api/internal/core/domain"
	"api/internal/core/service"
)

// LiveKitWebhookHandler receives LiveKit's signed webhooks (participant joined / left, room finished): the real
// time each person spends in the platform's video calls. LiveKit is the only caller; the signature is checked on
// the raw body before anything is parsed
type LiveKitWebhookHandler struct {
	meetings *service.MeetingService
	logger   zerolog.Logger
}

func NewLiveKitWebhookHandler(meetings *service.MeetingService, logger zerolog.Logger) *LiveKitWebhookHandler {
	return &LiveKitWebhookHandler{meetings: meetings, logger: logger}
}

// Receive: raw LiveKit WebhookEvent + Authorization (JWT) → 200 {status: ok | duplicate | ignored} · 401 bad
// signature · 400 unreadable body · 413 too large · 503 LiveKit not configured
func (h *LiveKitWebhookHandler) Receive(c fiber.Ctx) error {
	// Raw bytes as received (no decompression or binding), so the SHA-256 matches what LiveKit signed
	body := c.Request().Body()
	if len(body) > service.MaxLiveKitWebhookBytes {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{"error": fiber.Map{"code": "too_large", "message": "El cuerpo del webhook es demasiado grande."}})
	}
	status, err := h.meetings.HandleLiveKitWebhook(c.Context(), c.Get(fiber.HeaderAuthorization), body)
	if err != nil {
		if errors.Is(err, domain.ErrLiveKitPayload) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fiber.Map{"code": domain.ErrLiveKitPayload.Code, "message": domain.ErrLiveKitPayload.Message}})
		}
		if errors.Is(err, domain.ErrLiveKitSignature) {
			h.logger.Warn().Str("ip", c.IP()).Msg("livekit webhook rejected: invalid signature")
		}
		return fail(c, h.logger, err)
	}
	h.logger.Debug().Str("status", status).Msg("livekit webhook handled")
	return c.JSON(fiber.Map{"status": status})
}
