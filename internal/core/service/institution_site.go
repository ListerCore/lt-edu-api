package service

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"api/internal/core/domain"
)

// Public site and brand (Configuración › Sitio web): dirección sets the name, contact, colors and logo URL of its
// institution and uploads its cover image (kept in object storage, see institution_site_hero.go), and lt-edu-app shows them on the public pages and the panel of the
// deployment that serves it. Nothing here is secret: the public site is readable without a session

var (
	siteURLPattern   = regexp.MustCompile(`^https://[^\s<>"]+$`)
	siteColorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	whatsappPattern  = regexp.MustCompile(`^([0-9]{8,15})?$`)
)

// SiteView is the Configuración › Sitio web page: the saved site and whether this person may change it
type SiteView struct {
	Site    domain.InstitutionSite
	CanEdit bool
}

// Site reads the site of the institution for its settings page; whoever reads the institution file may see it
func (s *InstitutionService) Site(ctx context.Context, token, slug string) (SiteView, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return SiteView{}, err
	}
	site, err := s.repo.Site(ctx, sc.institution.ID)
	if err != nil {
		return SiteView{}, err
	}
	return SiteView{Site: site, CanEdit: membersManagers[sc.role]}, nil
}

// SaveSite replaces the whole site; only dirección (and the platform superadmin) may. The change is audited and
// announced, so open panels pick up the new brand
func (s *InstitutionService) SaveSite(ctx context.Context, token, slug string, in domain.InstitutionSite) (domain.InstitutionSite, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return domain.InstitutionSite{}, err
	}
	if !membersManagers[sc.role] {
		return domain.InstitutionSite{}, domain.ErrSiteReadOnly
	}
	if fields := validateSite(&in); len(fields) > 0 {
		return domain.InstitutionSite{}, domain.Validation(fields)
	}
	in.UpdatedByName = sc.userName
	out, err := s.repo.SaveSite(ctx, sc.institution.ID, in)
	if err != nil {
		return domain.InstitutionSite{}, err
	}
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site", EntityID: sc.institution.ID,
		Summary: "Actualizó el sitio web y la marca de la institución"})
	s.changed(ctx, sc, "site")
	return out, nil
}

// PublicSite is the site of an institution as its public pages show it, readable without a session. The
// institution's own name comes along so the page can fall back to it
func (s *InstitutionService) PublicSite(ctx context.Context, slug string) (domain.Institution, domain.InstitutionSite, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return domain.Institution{}, domain.InstitutionSite{}, domain.ErrNotFound
	}
	inst, err := s.repo.InstitutionBySlug(ctx, slug)
	if err != nil {
		return domain.Institution{}, domain.InstitutionSite{}, err
	}
	site, err := s.repo.Site(ctx, inst.ID)
	if err != nil {
		return domain.Institution{}, domain.InstitutionSite{}, err
	}
	return inst, site, nil
}

// validateSite trims every text (inner spaces collapse), lowercases the colors, keeps the digits of the WhatsApp
// number and drops empty highlights; it returns the message of each field that is still wrong
func validateSite(p *domain.InstitutionSite) map[string]string {
	fields := map[string]string{}
	limits := []struct {
		field string
		value *string
		max   int
	}{
		{"displayName", &p.DisplayName, 120}, {"tagline", &p.Tagline, 120}, {"description", &p.Description, 300},
		{"logoUrl", &p.LogoURL, 500}, {"phone", &p.Phone, 40},
		{"whatsappMessage", &p.WhatsAppMessage, 200}, {"emailInfo", &p.EmailInfo, 160}, {"emailSupport", &p.EmailSupport, 160},
		{"emailPrivacy", &p.EmailPrivacy, 160}, {"address", &p.Address, 200}, {"city", &p.City, 120}, {"mapsUrl", &p.MapsURL, 500},
		{"heroBadge", &p.HeroBadge, 80}, {"heroTitle", &p.HeroTitle, 120}, {"heroSubtitle", &p.HeroSubtitle, 300},
	}
	for _, l := range limits {
		*l.value = strings.Join(strings.Fields(*l.value), " ")
		if utf8.RuneCountInString(*l.value) > l.max {
			fields[l.field] = "Máximo " + itoa(l.max) + " caracteres."
		}
	}
	for field, url := range map[string]string{"logoUrl": p.LogoURL, "mapsUrl": p.MapsURL} {
		if url != "" && !siteURLPattern.MatchString(url) {
			fields[field] = "Escribe la dirección completa, con https://."
		}
	}
	for field, color := range map[string]*string{"primaryColor": &p.PrimaryColor, "accentColor": &p.AccentColor} {
		*color = strings.ToLower(strings.TrimSpace(*color))
		if *color != "" && !siteColorPattern.MatchString(*color) {
			fields[field] = "Usa un color en formato #rrggbb."
		}
	}
	p.WhatsAppNumber = strings.Map(func(r rune) rune {
		if r == ' ' || r == '+' || r == '-' {
			return -1
		}
		return r
	}, p.WhatsAppNumber)
	if !whatsappPattern.MatchString(p.WhatsAppNumber) {
		fields["whatsappNumber"] = "Solo números, con el código de país (51 y 9 dígitos)."
	}
	for field, email := range map[string]string{"emailInfo": p.EmailInfo, "emailSupport": p.EmailSupport, "emailPrivacy": p.EmailPrivacy} {
		if email != "" && !emailPattern.MatchString(email) {
			fields[field] = "Correo no válido."
		}
	}
	kept := make([]domain.SiteHighlight, 0, domain.MaxSiteHighlights)
	for _, h := range p.Highlights {
		h.Title, h.Text = strings.Join(strings.Fields(h.Title), " "), strings.Join(strings.Fields(h.Text), " ")
		if h.Title == "" && h.Text == "" {
			continue
		}
		if h.Title == "" || utf8.RuneCountInString(h.Title) > 40 || utf8.RuneCountInString(h.Text) > 120 {
			fields["highlights"] = "Cada destacado lleva un título (máximo 40 caracteres) y un texto de hasta 120."
		}
		kept = append(kept, h)
	}
	if len(kept) > domain.MaxSiteHighlights {
		fields["highlights"] = "Hasta " + itoa(domain.MaxSiteHighlights) + " destacados."
	}
	p.Highlights = kept
	return fields
}
