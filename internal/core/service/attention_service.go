package service

import (
	"context"
	"errors"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rs/zerolog"

	"api/internal/core/domain"
	"api/internal/core/port"
)

const (
	attentionPageSize    = 50
	attentionMaxPageSize = 100
	// A complaint is "por vencer" when this many business days or fewer are left
	dueSoonBusinessDays  = 3
	attentionMailTimeout = 45 * time.Second
	// consent_at as the browser reported it: not from the future, not older than a day
	consentFutureSkew = 5 * time.Minute
	consentMaxAge     = 24 * time.Hour
)

// Only dirección, secretaría and the platform superadmin work the contact inbox and the Libro de Reclamaciones
var attentionManagers = map[string]bool{domain.RoleSuperadmin: true, "director": true, "secretary": true}

// AttentionService runs the public contact form and the Libro de Reclamaciones: the anonymous submissions of an
// institution's site (behind Turnstile) and their handling in the panel
type AttentionService struct {
	repo    port.AttentionRepository
	captcha port.CaptchaVerifier
	mailer  port.Mailer
	auth    *AuthService
	audit   *AuditService
	logger  zerolog.Logger
	now     func() time.Time
	// async runs the mail after the request has its answer; tests run it inline
	async func(func())
}

func NewAttentionService(repo port.AttentionRepository, captcha port.CaptchaVerifier, mailer port.Mailer, auth *AuthService, audit *AuditService, logger zerolog.Logger) *AttentionService {
	return &AttentionService{repo: repo, captcha: captcha, mailer: mailer, auth: auth, audit: audit, logger: logger, now: time.Now,
		async: func(f func()) { go f() }}
}

// ---------- validation helpers ----------

var (
	spaces            = regexp.MustCompile(`\s+`)
	attentionPhone    = regexp.MustCompile(`^\+?[0-9]{9,15}$`)
	attentionDNI      = regexp.MustCompile(`^[0-9]{8}$`)
	attentionRUC      = regexp.MustCompile(`^(10|15|17|20)[0-9]{9}$`)
	attentionCE       = regexp.MustCompile(`^[A-Z0-9]{9,12}$`)
	attentionPassport = regexp.MustCompile(`^[A-Z0-9]{6,12}$`)
)

// oneLine collapses whitespace (names, addresses)
func oneLine(s string) string { return strings.TrimSpace(spaces.ReplaceAllString(s, " ")) }

// multiLine trims and normalizes line breaks (messages)
func multiLine(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"))
}

// digits keeps the leading + and the digits of a phone number
func cleanPhone(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for i, r := range s {
		if (r == '+' && i == 0) || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type fieldErrors map[string]string

func (f fieldErrors) length(field, value string, min, max int, message string) {
	n := utf8.RuneCountInString(value)
	if n < min || n > max {
		f[field] = message
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return domain.Validation(f)
}

// consentTime parses the moment the visitor ticked the box
func (s *AttentionService) consentTime(field, value string, f fieldErrors) time.Time {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	now := s.now()
	if err != nil || t.After(now.Add(consentFutureSkew)) || t.Before(now.Add(-consentMaxAge)) {
		f[field] = "Confirma de nuevo tu consentimiento."
		return time.Time{}
	}
	return t
}

func (s *AttentionService) institution(ctx context.Context, slug string) (domain.Institution, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return domain.Institution{}, domain.ErrInstitutionNotFound
	}
	inst, err := s.repo.InstitutionBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Institution{}, domain.ErrInstitutionNotFound
		}
		return domain.Institution{}, err
	}
	return inst, nil
}

// scope resolves the panel request and checks the role
func (s *AttentionService) scope(ctx context.Context, token, slug string) (institutionScope, error) {
	sc, err := resolveInstitution(ctx, s.auth, s.repo.InstitutionBySlug, token, slug)
	if err != nil {
		return institutionScope{}, err
	}
	if !attentionManagers[sc.role] {
		return institutionScope{}, domain.ErrAttentionForbidden
	}
	return sc, nil
}

func pageLimit(limit int) int {
	if limit <= 0 || limit > attentionMaxPageSize {
		return attentionPageSize
	}
	return limit
}

// sendMail delivers m after the request returns; the outcome goes to record. Logs carry ids and codes only, never the
// address or the text (Ley N.° 29733)
func (s *AttentionService) sendMail(ctx context.Context, entity, id string, m port.Mail, record func(context.Context, string, string) error) {
	ctx = context.WithoutCancel(ctx)
	s.async(func() {
		mctx, cancel := context.WithTimeout(ctx, attentionMailTimeout)
		defer cancel()
		status, code := domain.MailSent, ""
		if err := s.mailer.Send(mctx, m); err != nil {
			status, code = domain.MailFailed, "smtp_error"
			s.logger.Warn().Str("entity", entity).Str("id", id).Str("mail_error", code).Msg("attention mail not sent")
		}
		if err := record(ctx, status, code); err != nil {
			s.logger.Error().Err(err).Str("entity", entity).Str("id", id).Msg("attention mail status not recorded")
		}
	})
}

// ---------- public: contact form ----------

// ContactInput is the public contact form as lt-edu-app sends it
type ContactInput struct {
	InstitutionSlug string
	FullName        string
	Relation        string
	Email           string
	Phone           string
	Topic           string
	Interest        string
	Message         string
	ConsentAt       string
	CaptchaToken    string
}

// CreateContactRequest stores an inquiry of the site's visitor and mails the acknowledgement
func (s *AttentionService) CreateContactRequest(ctx context.Context, in ContactInput, meta domain.RequestMeta) (domain.ContactRequest, error) {
	if err := s.captcha.Verify(ctx, in.CaptchaToken, meta.IP); err != nil {
		return domain.ContactRequest{}, domain.ErrCaptchaFailed
	}
	f := fieldErrors{}
	r := domain.ContactRequest{
		FullName: oneLine(in.FullName), Relation: strings.TrimSpace(in.Relation), Email: normalizeEmail(in.Email), Phone: cleanPhone(in.Phone),
		Topic: strings.TrimSpace(in.Topic), Interest: oneLine(in.Interest), Message: multiLine(in.Message),
		ClientIP: meta.IP, UserAgent: truncateRunes(meta.UserAgent, 300),
	}
	f.length("full_name", r.FullName, 3, 120, "Ingresa tu nombre completo.")
	if !domain.ContactRelations[r.Relation] {
		f["relation"] = "Cuéntanos quién escribe."
	}
	if len(r.Email) > 160 || !validEmail(r.Email) {
		f["email"] = "Ingresa un correo válido."
	}
	if r.Phone != "" && !attentionPhone.MatchString(r.Phone) {
		f["phone"] = "Ingresa un teléfono de al menos 9 dígitos."
	}
	if !domain.ContactTopics[r.Topic] {
		f["topic"] = "Selecciona el motivo de tu consulta."
	}
	f.length("interest", r.Interest, 0, 120, "Usa como máximo 120 caracteres.")
	f.length("message", r.Message, 10, 2000, "Cuéntanos tu consulta (entre 10 y 2000 caracteres).")
	r.ConsentAt = s.consentTime("consent_at", in.ConsentAt, f)
	if err := f.err(); err != nil {
		return domain.ContactRequest{}, err
	}
	inst, err := s.institution(ctx, in.InstitutionSlug)
	if err != nil {
		return domain.ContactRequest{}, err
	}
	r.InstitutionID = inst.ID
	out, err := s.repo.CreateContactRequest(ctx, r, domain.AuditEvent{InstitutionID: inst.ID, UserName: "Formulario público", Module: "contact",
		Action: domain.AuditCreate, Entity: "contact_request", Summary: "Recibió una consulta · " + contactTopicLabels[r.Topic]})
	if err != nil {
		return domain.ContactRequest{}, err
	}
	providerName, _, err := s.repo.Provider(ctx, inst.ID)
	if err != nil {
		providerName = inst.Name
	}
	s.sendMail(ctx, "contact_request", out.ID, contactAckMail(out, providerName), func(c context.Context, status, code string) error {
		return s.repo.SetContactMail(c, out.ID, status, code)
	})
	return out, nil
}

// ---------- public: Libro de Reclamaciones ----------

// ComplaintInput is the public complaint sheet as lt-edu-app sends it
type ComplaintInput struct {
	InstitutionSlug    string
	FullName           string
	DocumentType       string
	DocumentNumber     string
	Address            string
	Phone              string
	Email              string
	GuardianName       *string
	ServiceDescription string
	Amount             *float64
	Kind               string
	Detail             string
	Request            string
	AcceptedAt         string
	CaptchaToken       string
}

// FileComplaint numbers and stores a sheet with its 15-business-day term, then mails the consumer a copy. The sheet is
// stored before the mail is tried: a mail failure never loses it
func (s *AttentionService) FileComplaint(ctx context.Context, in ComplaintInput, meta domain.RequestMeta) (domain.Complaint, error) {
	if err := s.captcha.Verify(ctx, in.CaptchaToken, meta.IP); err != nil {
		return domain.Complaint{}, domain.ErrCaptchaFailed
	}
	f := fieldErrors{}
	c := domain.Complaint{
		FullName: oneLine(in.FullName), DocumentType: strings.TrimSpace(in.DocumentType), DocumentNumber: strings.ToUpper(strings.TrimSpace(in.DocumentNumber)),
		Address: oneLine(in.Address), Phone: cleanPhone(in.Phone), Email: normalizeEmail(in.Email), ServiceDescription: oneLine(in.ServiceDescription),
		Kind: strings.TrimSpace(in.Kind), Detail: multiLine(in.Detail), Request: multiLine(in.Request),
		ClientIP: meta.IP, UserAgent: truncateRunes(meta.UserAgent, 300),
	}
	f.length("full_name", c.FullName, 3, 120, "Ingresa tu nombre completo.")
	switch c.DocumentType {
	case "dni":
		if !attentionDNI.MatchString(c.DocumentNumber) {
			f["document_number"] = "El DNI debe tener 8 dígitos."
		}
	case "ruc":
		if !attentionRUC.MatchString(c.DocumentNumber) {
			f["document_number"] = "Ingresa un RUC válido: 11 dígitos que empiezan con 10, 15, 17 o 20."
		}
	case "ce":
		if !attentionCE.MatchString(c.DocumentNumber) {
			f["document_number"] = "Ingresa un carné de extranjería válido."
		}
	case "passport":
		if !attentionPassport.MatchString(c.DocumentNumber) {
			f["document_number"] = "Ingresa un pasaporte válido."
		}
	default:
		f["document_type"] = "Selecciona el tipo de documento."
	}
	f.length("address", c.Address, 5, 200, "Ingresa tu domicilio.")
	if !attentionPhone.MatchString(c.Phone) {
		f["phone"] = "Ingresa un teléfono de al menos 9 dígitos."
	}
	if len(c.Email) > 160 || !validEmail(c.Email) {
		f["email"] = "Ingresa un correo válido."
	}
	if in.GuardianName != nil {
		c.GuardianName = oneLine(*in.GuardianName)
		f.length("guardian_name", c.GuardianName, 3, 120, "Ingresa el nombre del padre, madre o apoderado.")
	}
	f.length("service_description", c.ServiceDescription, 3, 300, "Describe el servicio contratado.")
	if in.Amount != nil {
		v := *in.Amount
		cents := math.Round(v * 100)
		if math.IsNaN(v) || v < 0 || v > 99_999_999.99 || math.Abs(v*100-cents) > 1e-6 {
			f["amount"] = "Ingresa un monto válido (hasta 2 decimales)."
		}
		amount := int64(cents)
		c.AmountCents = &amount
	}
	if !domain.ComplaintKinds[c.Kind] {
		f["kind"] = "Indica si es un reclamo o una queja."
	}
	f.length("detail", c.Detail, 10, 4000, "Describe lo ocurrido (entre 10 y 4000 caracteres).")
	f.length("request", c.Request, 5, 2000, "Indica qué solución solicitas.")
	c.AcceptedAt = s.consentTime("accepted_at", in.AcceptedAt, f)
	if err := f.err(); err != nil {
		return domain.Complaint{}, err
	}

	inst, err := s.institution(ctx, in.InstitutionSlug)
	if err != nil {
		return domain.Complaint{}, err
	}
	c.InstitutionID = inst.ID
	if c.ProviderName, c.ProviderAddress, err = s.repo.Provider(ctx, inst.ID); err != nil {
		return domain.Complaint{}, err
	}
	c.FiledAt = s.now()
	if c.DueOn, err = s.dueOn(ctx, c.FiledAt); err != nil {
		return domain.Complaint{}, err
	}
	out, err := s.repo.FileComplaint(ctx, c, func(saved domain.Complaint) domain.AuditEvent {
		return domain.AuditEvent{InstitutionID: inst.ID, UserName: "Formulario público", Module: "complaints", Action: domain.AuditCreate,
			Entity: "complaint", EntityID: saved.ID, Summary: "Registró la hoja " + saved.Code + " · " + complaintKindLabels[saved.Kind],
			Changes: map[string]any{"due_on": saved.DueOn.Format(time.DateOnly)}}
	})
	if err != nil {
		return domain.Complaint{}, err
	}
	s.sendComplaintCopy(ctx, out)
	return out, nil
}

// dueOn is the 15th business day after filed (America/Lima)
func (s *AttentionService) dueOn(ctx context.Context, filed time.Time) (time.Time, error) {
	from := domain.CivilDate(filed)
	// 15 business days fit in well under 40 calendar days, even across Fiestas Patrias or Semana Santa
	nonWorking, err := s.repo.NonWorkingDays(ctx, from, from.AddDate(0, 0, 40))
	if err != nil {
		return time.Time{}, err
	}
	due := domain.AddBusinessDays(filed, domain.ComplaintTermDays, nonWorking)
	if !hasYear(nonWorking, due.Year()) {
		// The national holidays of that year were not loaded: the term counts weekdays only
		s.logger.Warn().Int("year", due.Year()).Msg("attention.non_working_days has no holidays for this year")
	}
	return due, nil
}

func hasYear(days map[string]bool, year int) bool {
	prefix := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006-")
	for d := range days {
		if strings.HasPrefix(d, prefix) {
			return true
		}
	}
	return false
}

func (s *AttentionService) sendComplaintCopy(ctx context.Context, c domain.Complaint) {
	s.sendMail(ctx, "complaint", c.ID, complaintCopyMail(c), func(mc context.Context, status, code string) error {
		return s.repo.SetComplaintMail(mc, c.ID, status, code)
	})
}

func (s *AttentionService) sendComplaintAnswer(ctx context.Context, c domain.Complaint) {
	s.sendMail(ctx, "complaint_answer", c.ID, complaintAnswerMail(c), func(mc context.Context, status, _ string) error {
		return s.repo.SetComplaintResponseMail(mc, c.ID, status)
	})
}

// ---------- panel: contact inbox ----------

type ContactPage struct {
	Requests []domain.ContactRequest
	NextAt   *time.Time
	NextID   string
	HasMore  bool
}

func (s *AttentionService) ListContactRequests(ctx context.Context, token, slug string, f domain.ContactFilter) (ContactPage, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return ContactPage{}, err
	}
	if f.Status != "" && !domain.ContactStatuses[f.Status] {
		return ContactPage{}, domain.Validation(map[string]string{"status": "Estado no válido."})
	}
	if f.Topic != "" && !domain.ContactTopics[f.Topic] {
		return ContactPage{}, domain.Validation(map[string]string{"topic": "Motivo no válido."})
	}
	f.Limit = pageLimit(f.Limit)
	limit := f.Limit
	f.Limit++
	rows, err := s.repo.ContactRequests(ctx, sc.institution.ID, f)
	if err != nil {
		return ContactPage{}, err
	}
	page := ContactPage{Requests: rows}
	if len(rows) > limit {
		page.Requests, page.HasMore = rows[:limit], true
		last := page.Requests[limit-1]
		page.NextAt, page.NextID = &last.CreatedAt, last.ID
	}
	return page, nil
}

func (s *AttentionService) GetContactRequest(ctx context.Context, token, slug, id string) (domain.ContactRequest, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return domain.ContactRequest{}, err
	}
	if !validUUID(id) {
		return domain.ContactRequest{}, domain.ErrNotFound
	}
	return s.repo.ContactRequest(ctx, sc.institution.ID, id)
}

func (s *AttentionService) SetContactRequestStatus(ctx context.Context, token, slug, id, status, note string) (domain.ContactRequest, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return domain.ContactRequest{}, err
	}
	if !validUUID(id) {
		return domain.ContactRequest{}, domain.ErrNotFound
	}
	note = multiLine(note)
	f := fieldErrors{}
	if !domain.ContactStatuses[status] {
		f["status"] = "Estado no válido."
	}
	f.length("note", note, 0, 500, "Usa como máximo 500 caracteres.")
	if err := f.err(); err != nil {
		return domain.ContactRequest{}, err
	}
	before, err := s.repo.ContactRequest(ctx, sc.institution.ID, id)
	if err != nil {
		return domain.ContactRequest{}, err
	}
	out, err := s.repo.SetContactStatus(ctx, sc.institution.ID, id, status, note, sc.userID)
	if err != nil {
		return domain.ContactRequest{}, err
	}
	s.audit.Record(ctx, sc, AuditEntry{Module: "contact", Action: domain.AuditStatus, Entity: "contact_request", EntityID: id,
		Summary: "Marcó una consulta como «" + contactStatusLabels[status] + "»", Changes: map[string]any{"status": []string{before.Status, status}}})
	return out, nil
}

// ---------- panel: Libro de Reclamaciones ----------

type ComplaintPage struct {
	Complaints []domain.Complaint
	NextAt     *time.Time
	NextID     string
	HasMore    bool
	// Business days left per complaint id (negative: overdue), for the pending ones
	DaysLeft map[string]int
}

// lookahead loads the non-working days around today for the "days left" of the list
func (s *AttentionService) nonWorkingAround(ctx context.Context, today time.Time) (map[string]bool, error) {
	return s.repo.NonWorkingDays(ctx, today.AddDate(-1, 0, 0), today.AddDate(0, 3, 0))
}

func (s *AttentionService) today() time.Time { return domain.CivilDate(s.now()) }

func (s *AttentionService) dueSoonUntil(ctx context.Context) (time.Time, map[string]bool, error) {
	nonWorking, err := s.nonWorkingAround(ctx, s.today())
	if err != nil {
		return time.Time{}, nil, err
	}
	return domain.AddBusinessDays(s.now(), dueSoonBusinessDays, nonWorking), nonWorking, nil
}

func (s *AttentionService) ListComplaints(ctx context.Context, token, slug string, f domain.ComplaintFilter) (ComplaintPage, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return ComplaintPage{}, err
	}
	switch f.Due {
	case "":
		f.Due = domain.DueAny
	case domain.DueAny, domain.DueOpen, domain.DueSoon, domain.DueOverdue:
	default:
		return ComplaintPage{}, domain.Validation(map[string]string{"due": "Filtro no válido."})
	}
	if f.Status != "" && f.Status != domain.ComplaintPending && f.Status != domain.ComplaintAnswered {
		return ComplaintPage{}, domain.Validation(map[string]string{"status": "Estado no válido."})
	}
	if f.Year != 0 && (f.Year < 2000 || f.Year > 2999) {
		return ComplaintPage{}, domain.Validation(map[string]string{"year": "Año no válido."})
	}
	until, nonWorking, err := s.dueSoonUntil(ctx)
	if err != nil {
		return ComplaintPage{}, err
	}
	f.Today, f.DueSoonUntil = s.today(), until
	f.Limit = pageLimit(f.Limit)
	limit := f.Limit
	f.Limit++
	rows, err := s.repo.Complaints(ctx, sc.institution.ID, f)
	if err != nil {
		return ComplaintPage{}, err
	}
	page := ComplaintPage{Complaints: rows, DaysLeft: map[string]int{}}
	if len(rows) > limit {
		page.Complaints, page.HasMore = rows[:limit], true
		last := page.Complaints[limit-1]
		page.NextAt, page.NextID = &last.FiledAt, last.ID
	}
	for _, c := range page.Complaints {
		if c.Status == domain.ComplaintPending {
			page.DaysLeft[c.ID] = domain.BusinessDaysLeft(s.now(), c.DueOn, nonWorking)
		}
	}
	return page, nil
}

// ComplaintDetail is a sheet and, while pending, the business days left
type ComplaintDetail struct {
	Complaint domain.Complaint
	DaysLeft  int
}

func (s *AttentionService) detail(ctx context.Context, c domain.Complaint) (ComplaintDetail, error) {
	d := ComplaintDetail{Complaint: c}
	if c.Status == domain.ComplaintPending {
		nonWorking, err := s.nonWorkingAround(ctx, s.today())
		if err != nil {
			return ComplaintDetail{}, err
		}
		d.DaysLeft = domain.BusinessDaysLeft(s.now(), c.DueOn, nonWorking)
	}
	return d, nil
}

func (s *AttentionService) GetComplaint(ctx context.Context, token, slug, id string) (ComplaintDetail, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return ComplaintDetail{}, err
	}
	if !validUUID(id) {
		return ComplaintDetail{}, domain.ErrNotFound
	}
	c, err := s.repo.Complaint(ctx, sc.institution.ID, id)
	if err != nil {
		return ComplaintDetail{}, err
	}
	return s.detail(ctx, c)
}

// AnswerComplaint records the provider's official answer (once) and mails it to the consumer
func (s *AttentionService) AnswerComplaint(ctx context.Context, token, slug, id, response string) (ComplaintDetail, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return ComplaintDetail{}, err
	}
	if !validUUID(id) {
		return ComplaintDetail{}, domain.ErrNotFound
	}
	response = multiLine(response)
	f := fieldErrors{}
	f.length("response", response, 10, 4000, "Escribe la respuesta (entre 10 y 4000 caracteres).")
	if err := f.err(); err != nil {
		return ComplaintDetail{}, err
	}
	current, err := s.repo.Complaint(ctx, sc.institution.ID, id)
	if err != nil {
		return ComplaintDetail{}, err
	}
	out, err := s.repo.AnswerComplaint(ctx, sc.institution.ID, id, response, sc.userID, domain.AuditEvent{InstitutionID: sc.institution.ID,
		UserID: sc.userID, Role: sc.role, Module: "complaints", Action: domain.AuditUpdate, Entity: "complaint",
		Summary: "Respondió la hoja " + current.Code, Changes: map[string]any{"status": []string{domain.ComplaintPending, domain.ComplaintAnswered}}})
	if err != nil {
		return ComplaintDetail{}, err
	}
	s.sendComplaintAnswer(ctx, out)
	return s.detail(ctx, out)
}

// ResendComplaintMail sends the sheet copy again and, when the answer exists but its mail did not go out, the answer
func (s *AttentionService) ResendComplaintMail(ctx context.Context, token, slug, id string) (ComplaintDetail, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return ComplaintDetail{}, err
	}
	if !validUUID(id) {
		return ComplaintDetail{}, domain.ErrNotFound
	}
	c, err := s.repo.Complaint(ctx, sc.institution.ID, id)
	if err != nil {
		return ComplaintDetail{}, err
	}
	s.sendComplaintCopy(ctx, c)
	summary := "Reenvió la copia de la hoja " + c.Code
	if c.Status == domain.ComplaintAnswered && c.ResponseMailStatus != domain.MailSent {
		s.sendComplaintAnswer(ctx, c)
		summary = "Reenvió la copia y la respuesta de la hoja " + c.Code
	}
	s.audit.Record(ctx, sc, AuditEntry{Module: "complaints", Action: domain.AuditOther, Entity: "complaint", EntityID: c.ID, Summary: summary})
	return s.detail(ctx, c)
}

// ExportComplaints is the book of a year as CSV (UTF-8 with BOM, for Excel)
func (s *AttentionService) ExportComplaints(ctx context.Context, token, slug string, year int) (string, []byte, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return "", nil, err
	}
	if year == 0 {
		year = s.now().In(domain.Lima).Year()
	}
	if year < 2000 || year > 2999 {
		return "", nil, domain.Validation(map[string]string{"year": "Año no válido."})
	}
	rows, err := s.repo.ComplaintsOfYear(ctx, sc.institution.ID, year)
	if err != nil {
		return "", nil, err
	}
	content, err := complaintsCSV(rows)
	if err != nil {
		return "", nil, err
	}
	s.audit.Record(ctx, sc, AuditEntry{Module: "complaints", Action: domain.AuditOther, Entity: "complaint_book", EntityID: itoa(year),
		Summary: "Exportó el Libro de Reclamaciones " + itoa(year)})
	return "libro-de-reclamaciones-" + sc.institution.Slug + "-" + itoa(year) + ".csv", content, nil
}

func (s *AttentionService) Summary(ctx context.Context, token, slug string) (domain.AttentionSummary, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return domain.AttentionSummary{}, err
	}
	until, _, err := s.dueSoonUntil(ctx)
	if err != nil {
		return domain.AttentionSummary{}, err
	}
	return s.repo.AttentionSummary(ctx, sc.institution.ID, s.today(), until)
}

// ---------- labels ----------

var (
	contactTopicLabels = map[string]string{"admission": "Admisión", "academic": "Académico", "payments": "Pagos", "documents": "Documentos",
		"platform": "Plataforma", "other": "Otro"}
	contactStatusLabels = map[string]string{domain.ContactNew: "Nueva", domain.ContactInProgress: "En atención", domain.ContactAnswered: "Atendida",
		domain.ContactArchived: "Archivada"}
	complaintKindLabels = map[string]string{domain.ComplaintKindClaim: "Reclamo", domain.ComplaintKindComplaint: "Queja"}
	documentTypeLabels  = map[string]string{"dni": "DNI", "ce": "Carné de extranjería", "passport": "Pasaporte", "ruc": "RUC"}
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func validUUID(id string) bool { return uuidPattern.MatchString(id) }
