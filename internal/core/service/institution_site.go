package service

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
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
	// Where a button of the public site may lead: a full https address, a path of the site itself (never //host, which
	// leaves it, nor a backslash, which browsers read as a slash) or an anchor of the home page. javascript:, data: and
	// http: never match
	siteHrefPattern          = regexp.MustCompile(`^(https://[^\s<>"\\]+|/|/[^/\s<>"\\][^\s<>"\\]*|#[A-Za-z0-9_-]+)$`)
	youtubeIDPattern         = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	sectionRadiusPxPattern   = regexp.MustCompile(`^([0-9]|[1-3][0-9]|40)px$`)
	heroMediaRadiusPxPattern = regexp.MustCompile(`^([0-9]|[1-3][0-9]|4[0-8])px$`)
	heroMediaOffsetPattern   = regexp.MustCompile(`^offset:([0-9]|[1-9][0-9]|1[0-5][0-9]|160)px$`)
)

func isValidHeroMediaAlign(v string) bool {
	return v == "" || slices.Contains(domain.SiteHeroMediaAligns, v) || heroMediaOffsetPattern.MatchString(v)
}

func isValidSectionRadius(v string) bool {
	return v == "" || slices.Contains(domain.SiteSectionRadii, v) || sectionRadiusPxPattern.MatchString(v)
}

func isValidHeroMediaRadius(v string) bool {
	return v == "" || slices.Contains(domain.SiteHeroMediaRadii, v) || heroMediaRadiusPxPattern.MatchString(v)
}

// hasBrokenHeadlinePattern rejects gibberish like 5+ repeated identical letters ("aaaaaa") or
// unbroken 25+ char alphanumeric runs without spaces/hyphens/slashes that break hero wrapping.
func hasBrokenHeadlinePattern(s string) bool {
	if s == "" {
		return false
	}
	var prev rune
	run := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			low := unicode.ToLower(r)
			if low == prev {
				run++
				if run >= 5 {
					return true
				}
			} else {
				prev = low
				run = 1
			}
		} else {
			prev = 0
			run = 0
		}
	}
	plain := strings.ReplaceAll(s, "*", "")
	for _, field := range strings.Fields(plain) {
		if strings.HasPrefix(field, "https://") {
			continue
		}
		for _, part := range strings.FieldsFunc(field, func(r rune) bool { return r == '-' || r == '/' }) {
			alnum := 0
			for _, r := range part {
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					alnum++
				}
			}
			if alnum > 24 {
				return true
			}
		}
	}
	return false
}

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
	stored, err := s.repo.Site(ctx, sc.institution.ID)
	if err != nil {
		return domain.InstitutionSite{}, err
	}
	// Dirección edits the content; the look stays as the platform left it, whatever the request says
	if !sc.superadmin {
		keepPlatformLook(&in, stored)
	}
	if fields := validateSite(&in); len(fields) > 0 {
		return domain.InstitutionSite{}, domain.Validation(fields)
	}
	in.UpdatedByName = sc.userName
	out, err := s.repo.SaveSite(ctx, sc.institution.ID, in)
	if err != nil {
		return domain.InstitutionSite{}, err
	}
	s.dropUnusedSiteMedia(ctx, sc.institution.ID, stored.Sections, in.Sections)
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site", EntityID: sc.institution.ID,
		Summary: "Actualizó el sitio web y la marca de la institución"})
	s.changed(ctx, sc, "site")
	return out, nil
}

// keepPlatformLook drops what only the platform superadmin sets from a save by anyone else: the logo, the colors and
// the design (style, order and the variant of every block, the cover type included) stay as stored. The content —
// texts, highlights, sections and the split cover's promo, button and media (Hero) — is theirs to change
func keepPlatformLook(in *domain.InstitutionSite, stored domain.InstitutionSite) {
	in.LogoURL, in.PrimaryColor, in.AccentColor, in.Design = stored.LogoURL, stored.PrimaryColor, stored.AccentColor, nil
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
		// The subtitle keeps its line breaks (short structured lines under the title); every other text is one line
		if l.field == "heroSubtitle" {
			*l.value = cleanLines(*l.value)
		} else {
			*l.value = strings.Join(strings.Fields(*l.value), " ")
		}
		if utf8.RuneCountInString(*l.value) > l.max {
			fields[l.field] = "Máximo " + itoa(l.max) + " caracteres."
		} else if (l.field == "heroTitle" || l.field == "heroBadge") && hasBrokenHeadlinePattern(*l.value) {
			fields[l.field] = "Usa palabras reales separadas por espacios (sin repetir la misma letra seguida ni cadenas largas sin espacios)."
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
		h.Title, h.Text, h.Icon = strings.Join(strings.Fields(h.Title), " "), strings.Join(strings.Fields(h.Text), " "), strings.TrimSpace(h.Icon)
		if h.Title == "" && h.Text == "" {
			continue
		}
		if h.Title == "" || utf8.RuneCountInString(h.Title) > 40 || utf8.RuneCountInString(h.Text) > 120 {
			fields["highlights"] = "Cada destacado lleva un título (máximo 40 caracteres) y un texto de hasta 120."
		}
		if h.Icon != "" && !slices.Contains(domain.SiteBenefitIcons, h.Icon) {
			fields["highlights"] = "Hay un destacado con un ícono que no existe."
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
	if p.Hero != nil {
		validateHero(p.Hero, fields)
	}
	return fields
}

// cleanLines collapses the spaces inside each line and keeps the line breaks: Windows breaks become \n, blank lines at
// the ends go away and a run of blank lines inside shrinks to one
func cleanLines(v string) string {
	lines := strings.Split(strings.ReplaceAll(v, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" && (len(out) == 0 || out[len(out)-1] == "") {
			continue
		}
		out = append(out, line)
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

// extractYouTubeID parses an https YouTube URL (watch, youtu.be, shorts, embed, live) and returns the 11-char ID or "".
func extractYouTubeID(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	var id string
	switch host {
	case "youtu.be":
		id = strings.Trim(strings.Split(u.Path, "/")[1], "/")
	case "youtube.com", "www.youtube.com", "m.youtube.com", "www.youtube-nocookie.com":
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) == 1 && parts[0] == "watch" {
			id = u.Query().Get("v")
		} else if len(parts) >= 2 && (parts[0] == "embed" || parts[0] == "shorts" || parts[0] == "live") {
			id = parts[1]
		}
	}
	if !youtubeIDPattern.MatchString(id) {
		return ""
	}
	return id
}

// validateHero trims the optional content of the split cover, drops empty slides and reports what is still wrong under
// "hero.promo", "hero.primaryCta", "hero.secondaryCta", "hero.lines", "hero.layout", "hero.media" and "hero.slides".
func validateHero(h *domain.SiteHero, fields map[string]string) {
	clean := func(v string) string { return strings.Join(strings.Fields(v), " ") }
	too := func(v string, max int) bool { return utf8.RuneCountInString(v) > max }

	ly := &h.Layout
	ly.Align = strings.TrimSpace(ly.Align)
	ly.TitleGradient = strings.TrimSpace(ly.TitleGradient)
	ly.HighlightStyle = strings.TrimSpace(ly.HighlightStyle)
	ly.TitleSize = strings.TrimSpace(ly.TitleSize)
	ly.SubtitleSize = strings.TrimSpace(ly.SubtitleSize)
	ly.FontStyle = strings.TrimSpace(ly.FontStyle)
	ly.CTASize = strings.TrimSpace(ly.CTASize)
	ly.MediaPosition = strings.TrimSpace(ly.MediaPosition)
	ly.FrameStyle = strings.TrimSpace(ly.FrameStyle)
	ly.SectionSize = strings.TrimSpace(ly.SectionSize)
	ly.MediaSize = strings.TrimSpace(ly.MediaSize)
	ly.MediaAlign = strings.TrimSpace(ly.MediaAlign)
	if (ly.Align != "" && !slices.Contains(domain.SiteHeroAlignments, ly.Align)) ||
		(ly.TitleGradient != "" && !slices.Contains(domain.SiteHeroTitleGradients, ly.TitleGradient)) ||
		(ly.HighlightStyle != "" && !slices.Contains(domain.SiteHeroHighlightStyles, ly.HighlightStyle)) ||
		(ly.TitleSize != "" && !slices.Contains(domain.SiteHeroTitleSizes, ly.TitleSize)) ||
		(ly.SubtitleSize != "" && !slices.Contains(domain.SiteHeroSubtitleSizes, ly.SubtitleSize)) ||
		(ly.FontStyle != "" && !slices.Contains(domain.SiteHeroFontStyles, ly.FontStyle)) ||
		(ly.CTASize != "" && !slices.Contains(domain.SiteHeroCTASizes, ly.CTASize)) ||
		(ly.MediaPosition != "" && !slices.Contains(domain.SiteHeroMediaPositions, ly.MediaPosition)) ||
		(ly.FrameStyle != "" && !slices.Contains(domain.SiteHeroFrameStyles, ly.FrameStyle)) ||
		(ly.SectionSize != "" && !slices.Contains(domain.SiteHeroBlockSizes, ly.SectionSize)) ||
		(ly.MediaSize != "" && !slices.Contains(domain.SiteHeroBlockSizes, ly.MediaSize)) ||
		!isValidHeroMediaAlign(ly.MediaAlign) {
		fields["hero.layout"] = "La configuración de diseño o tipografía de la portada dividida no es válida."
	}
	if len(ly.ContentOrder) > 0 {
		order := make([]string, 0, len(domain.SiteHeroContentBlocks))
		for _, raw := range ly.ContentOrder {
			block := strings.TrimSpace(raw)
			if block == "" {
				continue
			}
			if !slices.Contains(domain.SiteHeroContentBlocks, block) {
				fields["hero.layout"] = "La configuración de diseño o tipografía de la portada dividida no es válida."
				break
			}
			if !slices.Contains(order, block) {
				order = append(order, block)
			}
		}
		if len(order) > 0 {
			for _, block := range domain.SiteHeroContentBlocks {
				if !slices.Contains(order, block) {
					order = append(order, block)
				}
			}
		}
		ly.ContentOrder = order
	}

	for _, ln := range []*domain.SiteHeroLine{&h.FeatureLine, &h.TrustLine} {
		ln.Icon = strings.TrimSpace(ln.Icon)
		ln.Text = clean(ln.Text)
		if too(ln.Text, 140) {
			fields["hero.lines"] = "Cada línea destacada admite hasta 140 caracteres."
		} else if ln.Enabled && ln.Text == "" {
			fields["hero.lines"] = "Escribe el texto de la línea destacada o desactívala."
		} else if ln.Icon != "" && !slices.Contains(domain.SiteBenefitIcons, ln.Icon) {
			fields["hero.lines"] = "Elige uno de los íconos disponibles para las líneas destacadas."
		}
	}

	pr := &h.Promo
	pr.Label, pr.OldValue, pr.Value, pr.Note = clean(pr.Label), clean(pr.OldValue), clean(pr.Value), clean(pr.Note)
	pr.Icon, pr.Tone, pr.NoteStyle = strings.TrimSpace(pr.Icon), strings.TrimSpace(pr.Tone), strings.TrimSpace(pr.NoteStyle)
	switch {
	case too(pr.Label, 40) || too(pr.OldValue, 30) || too(pr.Value, 30) || too(pr.Note, 60):
		fields["hero.promo"] = "La etiqueta admite hasta 40 caracteres, los precios hasta 30 y la nota hasta 60."
	case pr.Enabled && pr.Value == "":
		fields["hero.promo"] = "Escribe el valor de la promoción o desactívala."
	case (pr.Icon != "" && !slices.Contains(domain.SiteHeroPromoIcons, pr.Icon)) ||
		(pr.Tone != "" && !slices.Contains(domain.SiteHeroPromoTones, pr.Tone)) ||
		(pr.NoteStyle != "" && !slices.Contains(domain.SiteHeroPromoNoteStyles, pr.NoteStyle)):
		fields["hero.promo"] = "Hay una opción de estilo o ícono no válida en la promoción."
	}

	cta := &h.PrimaryCTA
	cta.Label, cta.Href, cta.Icon = clean(cta.Label), strings.TrimSpace(cta.Href), strings.TrimSpace(cta.Icon)
	switch {
	case too(cta.Label, 40):
		fields["hero.primaryCta"] = "El texto del botón admite hasta 40 caracteres."
	case cta.Href != "" && (too(cta.Href, 300) || !siteHrefPattern.MatchString(cta.Href)):
		fields["hero.primaryCta"] = "El destino del botón debe empezar con https://, / o #."
	case cta.Icon != "" && !slices.Contains(domain.SiteHeroCTAIcons, cta.Icon):
		fields["hero.primaryCta"] = "Elige uno de los íconos disponibles para el botón."
	}

	sec := &h.SecondaryCTA
	sec.Kind, sec.Label, sec.Href = strings.TrimSpace(sec.Kind), clean(sec.Label), strings.TrimSpace(sec.Href)
	sec.Icon, sec.Style = strings.TrimSpace(sec.Icon), strings.TrimSpace(sec.Style)
	switch {
	case (sec.Kind != "" && !slices.Contains(domain.SiteHeroSecondaryKinds, sec.Kind)) ||
		(sec.Style != "" && !slices.Contains(domain.SiteHeroSecondaryStyles, sec.Style)) ||
		(sec.Icon != "" && !slices.Contains(domain.SiteHeroCTAIcons, sec.Icon)):
		fields["hero.secondaryCta"] = "Hay una opción no válida en el botón secundario."
	case too(sec.Label, 40):
		fields["hero.secondaryCta"] = "El texto del botón secundario admite hasta 40 caracteres."
	case sec.Href != "" && (too(sec.Href, 300) || !siteHrefPattern.MatchString(sec.Href)):
		fields["hero.secondaryCta"] = "El destino del botón secundario debe empezar con https://, / o #."
	case !sec.Hide && sec.Kind == "custom" && (sec.Label == "" || sec.Href == ""):
		fields["hero.secondaryCta"] = "Un botón secundario personalizado necesita texto y destino."
	}

	mc := &h.Media
	mc.ControlsMode, mc.LogoPosition, mc.Radius = strings.TrimSpace(mc.ControlsMode), strings.TrimSpace(mc.LogoPosition), strings.TrimSpace(mc.Radius)
	if (mc.ControlsMode != "" && !slices.Contains(domain.SiteHeroMediaControls, mc.ControlsMode)) ||
		(mc.LogoPosition != "" && !slices.Contains(domain.SiteHeroLogoPositions, mc.LogoPosition)) ||
		!isValidHeroMediaRadius(mc.Radius) {
		fields["hero.media"] = "La configuración del reproductor multimedia no es válida."
	}

	slides := make([]domain.SiteHeroSlide, 0, domain.MaxSiteHeroSlides)
	for _, sl := range h.Slides {
		sl.Kind, sl.URL, sl.Alt, sl.PosterURL, sl.Caption = strings.TrimSpace(sl.Kind), strings.TrimSpace(sl.URL), clean(sl.Alt), strings.TrimSpace(sl.PosterURL), clean(sl.Caption)
		if sl.URL == "" && sl.Alt == "" && sl.PosterURL == "" && sl.Caption == "" {
			continue
		}
		// Auto-upgrade direct paste of a YouTube URL under "video" into "youtube"
		if sl.Kind == "video" && extractYouTubeID(sl.URL) != "" {
			sl.Kind = "youtube"
		}
		switch {
		case !slices.Contains(domain.SiteHeroSlideKinds, sl.Kind):
			fields["hero.slides"] = "Cada elemento multimedia es una imagen, un video o un enlace de YouTube."
		case sl.Kind == "youtube":
			ytID := extractYouTubeID(sl.URL)
			if ytID == "" {
				fields["hero.slides"] = "Ingresa una dirección válida de YouTube (https://youtube.com/watch?v=… o https://youtu.be/…)."
			} else {
				sl.URL = "https://www.youtube.com/watch?v=" + ytID
			}
		case sl.URL == "" || too(sl.URL, 500) || !siteURLPattern.MatchString(sl.URL):
			fields["hero.slides"] = "Escribe la dirección completa de cada imagen o video, con https://."
		case sl.PosterURL != "" && (too(sl.PosterURL, 500) || !siteURLPattern.MatchString(sl.PosterURL)):
			fields["hero.slides"] = "La imagen previa del video debe ser una dirección https://."
		case too(sl.Alt, 120):
			fields["hero.slides"] = "La descripción de cada elemento admite hasta 120 caracteres."
		case too(sl.Caption, 80):
			fields["hero.slides"] = "El título visible sobre el elemento admite hasta 80 caracteres."
		case sl.Kind == "image" && sl.Alt == "":
			fields["hero.slides"] = "Describe cada imagen en una frase (para lectores de pantalla)."
		}
		if _, hasSlideErr := fields["hero.slides"]; !hasSlideErr {
			if too(sl.Alt, 120) {
				fields["hero.slides"] = "La descripción de cada elemento admite hasta 120 caracteres."
			} else if too(sl.Caption, 80) {
				fields["hero.slides"] = "El título visible sobre el elemento admite hasta 80 caracteres."
			}
		}
		if sl.Kind == "image" {
			sl.PosterURL = ""
		}
		slides = append(slides, sl)
	}
	if len(slides) > domain.MaxSiteHeroSlides {
		fields["hero.slides"] = "Hasta " + itoa(domain.MaxSiteHeroSlides) + " imágenes o videos."
	}
	h.Slides = slides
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
	d.SectionRadius = strings.TrimSpace(d.SectionRadius)
	if !isValidSectionRadius(d.SectionRadius) {
		fields["design.sectionRadius"] = "Elige uno de los redondeos disponibles para las secciones."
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
	normalizeAnnouncementBar(&d.AnnouncementBar, fields)
	normalizeSectionStyles(d, fields)
	normalizePopup(d, fields)
	normalizeCustomizationLevel(d, fields)
	normalizeDesignTokens(d, fields)
	// "Nosotros" page and header (institution_site_about.go)
	normalizeAbout(d, fields)
	normalizeHeader(d, fields)
	normalizeGradientMarks(d, fields)
}

// sectionRule is what one block of the home page accepts: how many items, which keys, and the length of each text
// (0 forbids it, a negative value makes it required up to its absolute value)
type sectionRule struct {
	maxItems    int
	keys        []string
	title, text int
	// Item keys whose cards may carry an image (empty: no images in this block)
	imageKeys []string
}

var sectionRules = map[string]sectionRule{
	"platform":   {maxItems: 4, keys: domain.SitePlatformScreens, title: -60, text: 200, imageKeys: domain.SitePlatformScreens},
	"benefits":   {maxItems: 6, keys: domain.SiteBenefitIcons, title: -60, text: 200, imageKeys: domain.SiteBenefitIcons},
	"modalities": {maxItems: 3, keys: []string{"in_person", "blended", "distance"}, title: 60, text: 300, imageKeys: []string{"in_person", "blended", "distance"}},
	"structure":  {maxItems: 24, keys: domain.SiteStructureItemKeys, title: -100, text: 500},
	"enrollment": {maxItems: 16, keys: []string{"requirement", "step"}, title: -160, text: 300, imageKeys: []string{"step"}},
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
		var imageOK bool
		if sec.ImageURL, imageOK = cleanSectionImage(sec.ImageURL); !imageOK {
			fields[field] = "La imagen de la sección debe ser una imagen subida o una dirección completa con https://."
		}
		kept := make([]domain.SiteSectionItem, 0, len(sec.Items))
		for _, it := range sec.Items {
			it.Key, it.Title = strings.TrimSpace(it.Key), clean(it.Title)
			// Answers and explanations keep their line breaks; only the ends are trimmed
			it.Text = strings.TrimSpace(it.Text)
			if it.Title == "" && it.Text == "" {
				continue
			}
			if it.ImageURL, imageOK = cleanSectionImage(it.ImageURL); !imageOK {
				fields[field] = "La imagen de cada elemento debe ser una imagen subida o una dirección completa con https://."
			} else if it.ImageURL != "" && !slices.Contains(rule.imageKeys, it.Key) {
				fields[field] = "Este elemento no lleva imagen."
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
