package service

import (
	"context"
	"net/url"
	"regexp"
	"slices"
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
	// The logo, the colors and the design (style, order, variants) belong to the platform superadmin
	CanDesign bool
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
	return SiteView{Site: site, CanEdit: membersManagers[sc.role], CanDesign: sc.superadmin}, nil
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
	// Dirección edits the content; the look stays as the platform left it, whatever the request says
	if !sc.superadmin {
		stored, err := s.repo.Site(ctx, sc.institution.ID)
		if err != nil {
			return domain.InstitutionSite{}, err
		}
		in.LogoURL, in.PrimaryColor, in.AccentColor, in.Design = stored.LogoURL, stored.PrimaryColor, stored.AccentColor, nil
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
// institution's own name and kind come along so the page can fall back to them, and its structure (levels, grades and
// forms of attention) for the blocks that list it
type PublicSite struct {
	Institution    domain.Institution
	Site           domain.InstitutionSite
	Levels         []domain.PublicLevel
	AttentionModes []string
}

func (s *InstitutionService) PublicSite(ctx context.Context, slug string) (PublicSite, error) {
	inst, site, err := s.siteBySlug(ctx, slug)
	if err != nil {
		return PublicSite{}, err
	}
	levels, modes, err := s.repo.PublicStructure(ctx, inst.ID)
	if err != nil {
		return PublicSite{}, err
	}
	return PublicSite{Institution: inst, Site: site, Levels: levels, AttentionModes: modes}, nil
}

// siteBySlug is an institution with its saved site, found by its slug
func (s *InstitutionService) siteBySlug(ctx context.Context, slug string) (domain.Institution, domain.InstitutionSite, error) {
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
		{"facebookUrl", &p.FacebookURL, 300}, {"instagramUrl", &p.InstagramURL, 300}, {"youtubeUrl", &p.YouTubeURL, 300}, {"tiktokUrl", &p.TikTokURL, 300},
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
	for field, link := range map[string]string{"facebookUrl": p.FacebookURL, "instagramUrl": p.InstagramURL, "youtubeUrl": p.YouTubeURL, "tiktokUrl": p.TikTokURL} {
		if link != "" && !isSocialLink(link, domain.SiteSocialHosts[field]) {
			fields[field] = "Pega el enlace completo del perfil en esa red, con https://."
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
	if p.Sections != nil {
		validateSections(p.Sections, fields)
	}
	if p.Design != nil {
		normalizeDesign(p.Design, fields)
	}
	return fields
}

// isSocialLink tells whether the link is https and lives on one of the hosts or a subdomain of them
func isSocialLink(link string, hosts []string) bool {
	u, err := url.Parse(link)
	if err != nil || !siteURLPattern.MatchString(link) || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return slices.ContainsFunc(hosts, func(h string) bool { return host == h || strings.HasSuffix(host, "."+h) })
}

// normalizeDesign keeps the known blocks of the order once each and appends the missing ones (platform goes first: it
// follows the cover, and orders saved before it existed do not name it), and drops the variants of unknown blocks; a style or a variant that does not exist is an error
func normalizeDesign(d *domain.SiteDesign, fields map[string]string) {
	d.Style = strings.TrimSpace(d.Style)
	if d.Style != "" && !slices.Contains(domain.SiteStyles, d.Style) {
		fields["design.style"] = "Elige uno de los estilos disponibles."
	}
	order := make([]string, 0, len(domain.SiteOrderedBlocks))
	for _, b := range d.Order {
		if slices.Contains(domain.SiteOrderedBlocks, b) && !slices.Contains(order, b) {
			order = append(order, b)
		}
	}
	if !slices.Contains(order, "platform") {
		order = slices.Insert(order, 0, "platform")
	}
	for _, b := range domain.SiteOrderedBlocks {
		if !slices.Contains(order, b) {
			order = append(order, b)
		}
	}
	d.Order = order
	variants := map[string]string{}
	for block, v := range d.Variants {
		allowed, ok := domain.SiteVariants[block]
		if !ok || v == "" {
			continue
		}
		if !slices.Contains(allowed, v) {
			fields["design.variants"] = "Hay una sección con un diseño que no existe."
			continue
		}
		variants[block] = v
	}
	d.Variants = variants
}

// sectionRule is what one block of the home page accepts: how many items, which keys, and the length of each text
// (0 forbids it, a negative value makes it required up to its absolute value)
type sectionRule struct {
	maxItems    int
	keys        []string
	title, text int
}

var sectionRules = map[string]sectionRule{
	"platform":   {maxItems: 4, keys: domain.SitePlatformScreens, title: -60, text: 200},
	"benefits":   {maxItems: 6, keys: domain.SiteBenefitIcons, title: -60, text: 200},
	"modalities": {maxItems: 3, keys: []string{"in_person", "blended", "distance"}, title: 60, text: 300},
	"structure":  {},
	"enrollment": {maxItems: 16, keys: []string{"requirement", "step"}, title: -160, text: 300},
	"faq":        {maxItems: 12, title: -200, text: -1000},
	"cta":        {},
}

// validateSections trims the texts of every block, drops empty items and reports each block that is still wrong
// under "sections.<block>"
func validateSections(p *domain.SiteSections, fields map[string]string) {
	clean := func(v string) string { return strings.Join(strings.Fields(v), " ") }
	for name, sec := range map[string]*domain.SiteSection{"platform": &p.Platform, "benefits": &p.Benefits, "modalities": &p.Modalities, "structure": &p.Structure,
		"enrollment": &p.Enrollment, "faq": &p.FAQ, "cta": &p.CTA} {
		rule, field := sectionRules[name], "sections."+name
		sec.Kicker, sec.Title, sec.Subtitle = clean(sec.Kicker), clean(sec.Title), clean(sec.Subtitle)
		if utf8.RuneCountInString(sec.Kicker) > 60 || utf8.RuneCountInString(sec.Title) > 120 || utf8.RuneCountInString(sec.Subtitle) > 300 {
			fields[field] = "La etiqueta admite hasta 60 caracteres, el título hasta 120 y la descripción hasta 300."
		}
		kept := make([]domain.SiteSectionItem, 0, len(sec.Items))
		for _, it := range sec.Items {
			it.Key, it.Title = strings.TrimSpace(it.Key), clean(it.Title)
			// Answers and explanations keep their line breaks; only the ends are trimmed
			it.Text = strings.TrimSpace(it.Text)
			if it.Title == "" && it.Text == "" {
				continue
			}
			if msg := checkSectionItem(rule, it); msg != "" {
				fields[field] = msg
			}
			kept = append(kept, it)
		}
		if len(kept) > rule.maxItems {
			fields[field] = "Hasta " + itoa(rule.maxItems) + " elementos en esta sección."
		}
		sec.Items = kept
	}
	steps := 0
	for _, it := range p.Enrollment.Items {
		if it.Key == "step" {
			steps++
		}
	}
	if steps > 6 {
		fields["sections.enrollment"] = "Hasta 6 pasos de matrícula."
	}
}

func checkSectionItem(rule sectionRule, it domain.SiteSectionItem) string {
	if rule.maxItems == 0 {
		return "Esta sección no lleva elementos."
	}
	if len(rule.keys) > 0 && !slices.Contains(rule.keys, it.Key) {
		return "Hay un elemento con un tipo no válido."
	}
	for _, f := range []struct {
		value string
		limit int
		label string
	}{{it.Title, rule.title, "título"}, {it.Text, rule.text, "texto"}} {
		n, limit := utf8.RuneCountInString(f.value), f.limit
		switch {
		case limit == 0 && n > 0:
			return "Esta sección no usa " + f.label + " en sus elementos."
		case limit < 0 && n == 0:
			return "Cada elemento necesita su " + f.label + "."
		case limit < 0:
			limit = -limit
		}
		if n > limit {
			return "El " + f.label + " de cada elemento admite hasta " + itoa(limit) + " caracteres."
		}
	}
	return ""
}
