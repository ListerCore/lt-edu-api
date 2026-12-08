package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"api/internal/core/service"
)

// AttentionHandler serves the public forms of an institution's site: POST /api/v1/contact-requests and
// POST /api/v1/complaints. lt-edu-app's server is the only caller; it sets institution_slug from its own
// configuration (APP__SITE__INSTITUTION) and relays the visitor's Turnstile token as X-Captcha-Token
type AttentionHandler struct {
	attention *service.AttentionService
	logger    zerolog.Logger
}

func NewAttentionHandler(attention *service.AttentionService, logger zerolog.Logger) *AttentionHandler {
	return &AttentionHandler{attention: attention, logger: logger}
}

type contactRequestBody struct {
	InstitutionSlug string `json:"institution_slug"`
	FullName        string `json:"full_name"`
	Relation        string `json:"relation"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	Topic           string `json:"topic"`
	Interest        string `json:"interest"`
	Message         string `json:"message"`
	ConsentAt       string `json:"consent_at"`
}

// CreateContactRequest: 201 {id}
func (h *AttentionHandler) CreateContactRequest(c fiber.Ctx) error {
	body, err := bind[contactRequestBody](c)
	if err != nil {
		return fail(c, h.logger, err)
	}
	r, err := h.attention.CreateContactRequest(c.Context(), service.ContactInput{InstitutionSlug: body.InstitutionSlug, FullName: body.FullName,
		Relation: body.Relation, Email: body.Email, Phone: body.Phone, Topic: body.Topic, Interest: body.Interest, Message: body.Message,
		ConsentAt: body.ConsentAt, CaptchaToken: captchaToken(c)}, meta(c))
	if err != nil {
		return fail(c, h.logger, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": r.ID})
}

type complaintBody struct {
	InstitutionSlug    string   `json:"institution_slug"`
	FullName           string   `json:"full_name"`
	DocumentType       string   `json:"document_type"`
	DocumentNumber     string   `json:"document_number"`
	Address            string   `json:"address"`
	Phone              string   `json:"phone"`
	Email              string   `json:"email"`
	GuardianName       *string  `json:"guardian_name"`
	ServiceDescription string   `json:"service_description"`
	Amount             *float64 `json:"amount"`
	Kind               string   `json:"kind"`
	Detail             string   `json:"detail"`
	Request            string   `json:"request"`
	AcceptedAt         string   `json:"accepted_at"`
}

// CreateComplaint: 201 {id, code, filed_at, due_on}
func (h *AttentionHandler) CreateComplaint(c fiber.Ctx) error {
	body, err := bind[complaintBody](c)
	if err != nil {
		return fail(c, h.logger, err)
	}
	r, err := h.attention.FileComplaint(c.Context(), service.ComplaintInput{InstitutionSlug: body.InstitutionSlug, FullName: body.FullName,
		DocumentType: body.DocumentType, DocumentNumber: body.DocumentNumber, Address: body.Address, Phone: body.Phone, Email: body.Email,
		GuardianName: body.GuardianName, ServiceDescription: body.ServiceDescription, Amount: body.Amount, Kind: body.Kind, Detail: body.Detail,
		Request: body.Request, AcceptedAt: body.AcceptedAt, CaptchaToken: captchaToken(c)}, meta(c))
	if err != nil {
		return fail(c, h.logger, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": r.ID, "code": r.Code, "filed_at": r.FiledAt.UTC().Format(time.RFC3339),
		"due_on": r.DueOn.Format(time.DateOnly)})
}
