package service

import (
	"slices"
	"strings"
	"unicode/utf8"

	"api/internal/core/domain"
)

// "Nosotros" page (design.about) and the public header (design.header). Only the platform superadmin reaches this with
// a design (SaveSite drops it for anyone else). Texts are trimmed and capped, images and links must be safe, and an
// unknown kind or menu key is reported; a missing page or header stays missing

// aboutLimit is the longest text each field of the page takes
var aboutLimit = struct {
	navLabel, badge, title, subtitle, body, eyebrow, itemTitle, itemText, itemValue, tag, icon, ctaLabel int
}{navLabel: 30, badge: 80, title: 160, subtitle: 400, body: 2000, eyebrow: 60, itemTitle: 120, itemText: 400, itemValue: 160, tag: 40, icon: 40, ctaLabel: 40}

// normalizeAbout checks the "Nosotros" page; every problem is reported under "design.about"
func normalizeAbout(d *domain.SiteDesign, fields map[string]string) {
	a := d.About
	if a == nil {
		return
	}
	fail := func(msg string) {
		if _, ok := fields["design.about"]; !ok {
			fields["design.about"] = msg
		}
	}
	text := func(v *string, max int) {
		*v = strings.TrimSpace(*v)
		if utf8.RuneCountInString(*v) > max {
			fail("Un texto de la página Nosotros es demasiado largo (máximo " + itoa(max) + " caracteres).")
		}
	}
	image := func(v *string) {
		clean, ok := cleanSectionImage(*v)
		*v = clean
		if !ok {
			fail("Sube la imagen o escribe su dirección completa, con https://.")
		}
	}
	href := func(v *string) {
		*v = strings.TrimSpace(*v)
		if *v != "" && (utf8.RuneCountInString(*v) > 300 || !siteHrefPattern.MatchString(*v)) {
			fail("Los enlaces de la página Nosotros deben empezar con https://, / o #.")
		}
	}
	// items cleans a list of cards, rows or chips, capped at max; fully empty ones are dropped (the form keeps blank rows)
	items := func(list []domain.SiteAboutItem, max int) []domain.SiteAboutItem {
		if len(list) > max {
			fail("Hay demasiados elementos en un bloque de la página Nosotros (máximo " + itoa(max) + ").")
			list = list[:max]
		}
		out := make([]domain.SiteAboutItem, 0, len(list))
		for _, it := range list {
			text(&it.Title, aboutLimit.itemTitle)
			text(&it.Text, aboutLimit.itemText)
			text(&it.Value, aboutLimit.itemValue)
			text(&it.Tag, aboutLimit.tag)
			text(&it.Icon, aboutLimit.icon)
			image(&it.ImageURL)
			href(&it.Href)
			if it.Title == "" && it.Text == "" && it.Value == "" && it.ImageURL == "" {
				continue
			}
			out = append(out, it)
		}
		return out
	}
	// bullets trims a check list and drops the empty lines
	bullets := func(list []string) []string {
		if len(list) > domain.MaxSiteAboutBullets {
			fail("Hasta " + itoa(domain.MaxSiteAboutBullets) + " líneas por lista.")
			list = list[:domain.MaxSiteAboutBullets]
		}
		out := make([]string, 0, len(list))
		for _, b := range list {
			text(&b, aboutLimit.itemTitle)
			if b != "" {
				out = append(out, b)
			}
		}
		return out
	}
	text(&a.NavLabel, aboutLimit.navLabel)
	text(&a.Badge, aboutLimit.badge)
	text(&a.Kicker, aboutLimit.eyebrow)
	text(&a.Title, aboutLimit.title)
	text(&a.Subtitle, aboutLimit.subtitle)
	image(&a.ImageURL)
	text(&a.CTALabel, aboutLimit.ctaLabel)
	text(&a.SecondaryCTALabel, aboutLimit.ctaLabel)
	href(&a.CTAHref)
	href(&a.SecondaryCTAHref)
	text(&a.PeopleCaption, aboutLimit.itemTitle)
	a.Stats = items(a.Stats, domain.MaxSiteAboutStats)
	a.SubnavActions = items(a.SubnavActions, domain.MaxSiteAboutActions)
	for i := range a.SubnavActions {
		if t := a.SubnavActions[i].Tag; t != "" && !slices.Contains(domain.SiteAboutActions, t) {
			fail("Hay un botón de la barra de secciones con un estilo que no existe.")
		}
	}
	if len(a.PeopleImages) > domain.MaxSiteAboutPeople {
		fail("Hasta " + itoa(domain.MaxSiteAboutPeople) + " fotos en la tarjeta de portada.")
		a.PeopleImages = a.PeopleImages[:domain.MaxSiteAboutPeople]
	}
	people := make([]string, 0, len(a.PeopleImages))
	for _, p := range a.PeopleImages {
		image(&p)
		if p != "" {
			people = append(people, p)
		}
	}
	a.PeopleImages = people
	if len(a.Sections) > domain.MaxSiteAboutSections {
		fail("Hasta " + itoa(domain.MaxSiteAboutSections) + " bloques en la página Nosotros.")
		a.Sections = a.Sections[:domain.MaxSiteAboutSections]
	}
	for i := range a.Sections {
		s := &a.Sections[i]
		s.Kind = strings.TrimSpace(s.Kind)
		if !slices.Contains(domain.SiteAboutKinds, s.Kind) {
			fail("Hay un bloque de la página Nosotros que no existe.")
		}
		s.Tone = strings.TrimSpace(s.Tone)
		if s.Tone != "" && !slices.Contains(domain.SiteAboutTones, s.Tone) {
			fail("Hay un bloque de la página Nosotros con un fondo que no existe.")
		}
		text(&s.NavLabel, aboutLimit.navLabel)
		text(&s.Eyebrow, aboutLimit.eyebrow)
		text(&s.Title, aboutLimit.title)
		text(&s.Subtitle, aboutLimit.subtitle)
		text(&s.Body, aboutLimit.body)
		text(&s.Lead, aboutLimit.subtitle)
		text(&s.SideTitle, aboutLimit.eyebrow)
		image(&s.ImageURL)
		text(&s.CTALabel, aboutLimit.ctaLabel)
		text(&s.SecondaryCTALabel, aboutLimit.ctaLabel)
		href(&s.CTAHref)
		href(&s.SecondaryCTAHref)
		s.Items = items(s.Items, domain.MaxSiteAboutItems)
		s.SideItems = items(s.SideItems, domain.MaxSiteAboutItems)
		s.Bullets = bullets(s.Bullets)
		if c := s.ImageCaption; c != nil {
			text(&c.Tag, aboutLimit.tag)
			text(&c.Title, aboutLimit.itemTitle)
			text(&c.Text, aboutLimit.itemText)
			text(&c.Badge, aboutLimit.tag)
			text(&c.BadgeNote, aboutLimit.tag)
		}
		if f := s.Feature; f != nil {
			text(&f.Eyebrow, aboutLimit.eyebrow)
			text(&f.Title, aboutLimit.title)
			text(&f.Text, aboutLimit.body)
			text(&f.LinkLabel, aboutLimit.ctaLabel)
			href(&f.LinkHref)
			f.Bullets = bullets(f.Bullets)
		}
	}
}

// normalizeGradientMarks checks the closed catalogs and the #rrggbb stops of the gradient marks (reported under
// "design.gradientMarks"); empty options read as the defaults, and the own palette needs its first and last colors
func normalizeGradientMarks(d *domain.SiteDesign, fields map[string]string) {
	g := d.GradientMarks
	if g == nil {
		return
	}
	for _, opt := range []struct {
		v     *string
		known []string
	}{{&g.Palette, domain.SiteGradientPalettes}, {&g.Shape, domain.SiteGradientShapes}, {&g.Direction, domain.SiteGradientDirections}} {
		*opt.v = strings.ToLower(strings.TrimSpace(*opt.v))
		if *opt.v != "" && !slices.Contains(opt.known, *opt.v) {
			fields["design.gradientMarks"] = "Elige un color, una forma y una dirección de la lista."
		}
	}
	for _, c := range []*string{&g.CustomFrom, &g.CustomVia, &g.CustomTo} {
		*c = strings.ToLower(strings.TrimSpace(*c))
		if *c != "" && !siteColorPattern.MatchString(*c) {
			fields["design.gradientMarks"] = "Los colores del degradado propio deben usar el formato #rrggbb."
		}
	}
	if g.Palette == "propio" && (g.CustomFrom == "" || g.CustomTo == "") {
		fields["design.gradientMarks"] = "El degradado propio necesita al menos el color inicial y el final."
	}
}

// normalizeHeader keeps the known menu keys once each and checks the button colors (reported under "design.header")
func normalizeHeader(d *domain.SiteDesign, fields map[string]string) {
	h := d.Header
	if h == nil {
		return
	}
	known := func(keys []string) []string {
		out := make([]string, 0, len(keys))
		for _, k := range keys {
			k = strings.TrimSpace(k)
			if slices.Contains(domain.SiteHeaderNavKey, k) && !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
		return out
	}
	h.NavOrder = known(h.NavOrder)
	h.NavHidden = known(h.NavHidden)
	for _, c := range []*string{&h.ButtonBg, &h.ButtonText, &h.SecondaryBg, &h.SecondaryText} {
		*c = strings.ToLower(strings.TrimSpace(*c))
		if *c != "" && !siteColorPattern.MatchString(*c) {
			fields["design.header"] = "Los colores de los botones deben usar el formato #rrggbb."
		}
	}
}
