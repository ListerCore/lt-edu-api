package service

import (
	"strings"
	"testing"

	"api/internal/core/domain"
)

func TestValidateSiteNormalizes(t *testing.T) {
	in := domain.InstitutionSite{
		DisplayName:    "  CEBA   Joseph  Lister ",
		PrimaryColor:   " #0B1A93 ",
		WhatsAppNumber: "+51 929 525 631",
		LogoURL:        "https://res.cloudinary.com/demo/image/upload/escudo.png",
		Highlights: []domain.SiteHighlight{
			{Title: " 100 %  virtual ", Text: "Clases en vivo"},
			{Title: "", Text: ""},
		},
	}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	if in.DisplayName != "CEBA Joseph Lister" {
		t.Errorf("display name not collapsed: %q", in.DisplayName)
	}
	if in.PrimaryColor != "#0b1a93" {
		t.Errorf("color not lowercased: %q", in.PrimaryColor)
	}
	if in.WhatsAppNumber != "51929525631" {
		t.Errorf("whatsapp not reduced to digits: %q", in.WhatsAppNumber)
	}
	if len(in.Highlights) != 1 || in.Highlights[0].Title != "100 % virtual" {
		t.Errorf("highlights not cleaned: %+v", in.Highlights)
	}
}

func TestValidateSiteRejects(t *testing.T) {
	in := domain.InstitutionSite{
		LogoURL:        "http://inseguro.example/logo.png",
		MapsURL:        "javascript:alert(1)",
		PrimaryColor:   "azul",
		WhatsAppNumber: "abc",
		EmailInfo:      "no-es-correo",
		HeroTitle:      strings.Repeat("x", 121),
		// Five: one over the limit of four
		Highlights: []domain.SiteHighlight{{Title: "a", Text: "b"}, {Title: "c", Text: "d"}, {Title: "e", Text: "f"}, {Title: "g", Text: "h"}, {Title: "i", Text: "j"}},
	}
	fields := validateSite(&in)
	for _, f := range []string{"logoUrl", "mapsUrl", "primaryColor", "whatsappNumber", "emailInfo", "heroTitle", "highlights"} {
		if fields[f] == "" {
			t.Errorf("expected an error on %s, got %v", f, fields)
		}
	}
}

func TestValidateSiteEmptyIsValid(t *testing.T) {
	in := domain.InstitutionSite{}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("an empty site keeps the platform brand and must be valid: %v", fields)
	}
	if in.Highlights == nil {
		t.Error("highlights should be an empty list, not nil")
	}
}

func TestValidateSectionsCleansAndKeeps(t *testing.T) {
	in := domain.InstitutionSite{Sections: &domain.SiteSections{
		Benefits: domain.SiteSection{Enabled: true, Title: "  Por qué   estudiar aquí ", Items: []domain.SiteSectionItem{
			{Key: "award", Title: " Autorizado ", Text: "Por el MINEDU"},
			{Key: "clock", Title: "", Text: ""},
		}},
		Enrollment: domain.SiteSection{Enabled: true, Items: []domain.SiteSectionItem{
			{Key: "requirement", Title: "Copia de DNI"},
			{Key: "step", Title: "Escríbenos", Text: "Por WhatsApp\no por correo"},
		}},
		FAQ: domain.SiteSection{Enabled: true, Items: []domain.SiteSectionItem{{Title: "¿Es oficial?", Text: "Sí."}}},
		CTA: domain.SiteSection{Enabled: true, Title: "¿Listo?"},
	}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	s := in.Sections
	if s.Benefits.Title != "Por qué estudiar aquí" || len(s.Benefits.Items) != 1 || s.Benefits.Items[0].Title != "Autorizado" {
		t.Errorf("benefits not cleaned: %+v", s.Benefits)
	}
	if s.Enrollment.Items[1].Text != "Por WhatsApp\no por correo" {
		t.Errorf("a step's text must keep its line breaks: %q", s.Enrollment.Items[1].Text)
	}
}

func TestValidateSectionsRejects(t *testing.T) {
	many := make([]domain.SiteSectionItem, 13)
	for i := range many {
		many[i] = domain.SiteSectionItem{Title: "¿Pregunta?", Text: "Respuesta"}
	}
	in := domain.InstitutionSite{Sections: &domain.SiteSections{
		Benefits:   domain.SiteSection{Items: []domain.SiteSectionItem{{Key: "rocket", Title: "Rápido"}}},
		Modalities: domain.SiteSection{Items: []domain.SiteSectionItem{{Key: "online", Text: "Por internet"}}},
		Enrollment: domain.SiteSection{Items: []domain.SiteSectionItem{{Key: "requirement", Text: "sin título"}}},
		FAQ:        domain.SiteSection{Items: many},
		CTA:        domain.SiteSection{Title: strings.Repeat("x", 121), Items: []domain.SiteSectionItem{{Title: "no va"}}},
		Structure:  domain.SiteSection{Items: []domain.SiteSectionItem{{Title: "no va"}}},
	}}
	fields := validateSite(&in)
	for _, f := range []string{"benefits", "modalities", "enrollment", "faq", "cta", "structure"} {
		if fields["sections."+f] == "" {
			t.Errorf("expected an error on sections.%s, got %v", f, fields)
		}
	}
}

func TestValidateSectionsAnswerRequired(t *testing.T) {
	in := domain.InstitutionSite{Sections: &domain.SiteSections{FAQ: domain.SiteSection{Items: []domain.SiteSectionItem{{Title: "¿Sin respuesta?"}}}}}
	if fields := validateSite(&in); fields["sections.faq"] == "" {
		t.Fatalf("a question without its answer must be rejected: %v", fields)
	}
}

func TestNormalizeDesign(t *testing.T) {
	in := domain.InstitutionSite{Design: &domain.SiteDesign{
		Style:         "institutional",
		SectionRadius: " lg ",
		Order:         []string{"faq", "faq", "nope", "enrollment"},
		Variants:      map[string]string{"benefits": "grid", "unknown": "x", "faq": ""},
	}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	want := []string{"platform", "faq", "enrollment", "benefits", "modalities", "structure"}
	if strings.Join(in.Design.Order, ",") != strings.Join(want, ",") {
		t.Errorf("order = %v, want %v", in.Design.Order, want)
	}
	if len(in.Design.Variants) != 1 || in.Design.Variants["benefits"] != "grid" {
		t.Errorf("variants = %v", in.Design.Variants)
	}
	if in.Design.SectionRadius != "lg" {
		t.Errorf("sectionRadius = %q, want lg", in.Design.SectionRadius)
	}
}

func TestNormalizeDesignRejects(t *testing.T) {
	in := domain.InstitutionSite{Design: &domain.SiteDesign{Style: "neon", SectionRadius: "round", Variants: map[string]string{"benefits": "carousel"}}}
	fields := validateSite(&in)
	if fields["design.style"] == "" || fields["design.variants"] == "" || fields["design.sectionRadius"] == "" {
		t.Fatalf("expected errors on style, sectionRadius and variants, got %v", fields)
	}
}

func TestValidateSectionsKicker(t *testing.T) {
	in := domain.InstitutionSite{Sections: &domain.SiteSections{Benefits: domain.SiteSection{Kicker: strings.Repeat("k", 61)}}}
	if fields := validateSite(&in); fields["sections.benefits"] == "" {
		t.Fatalf("a kicker over 60 characters must be rejected: %v", fields)
	}
}

func TestValidateSiteHighlightsFourWithIcons(t *testing.T) {
	in := domain.InstitutionSite{Highlights: []domain.SiteHighlight{
		{Title: "Virtual", Icon: " smartphone "}, {Title: "Certificado", Icon: "award"}, {Title: "Horarios"}, {Title: "Docentes", Icon: "users"},
	}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("four highlights with known icons must be valid: %v", fields)
	}
	if in.Highlights[0].Icon != "smartphone" || in.Highlights[2].Icon != "" {
		t.Errorf("icons not cleaned: %+v", in.Highlights)
	}
	bad := domain.InstitutionSite{Highlights: []domain.SiteHighlight{{Title: "x", Icon: "rocket"}}}
	if fields := validateSite(&bad); fields["highlights"] == "" {
		t.Fatalf("an icon outside the catalog must be rejected: %v", fields)
	}
}

func TestNormalizeDesignHero(t *testing.T) {
	for _, c := range []struct {
		variant string
		want    string
		invalid bool
	}{{"", "", false}, {"cover", "cover", false}, {"split_showcase", "split_showcase", false}, {"carousel", "", true}} {
		in := domain.InstitutionSite{Design: &domain.SiteDesign{Variants: map[string]string{"hero": c.variant}}}
		fields := validateSite(&in)
		if c.invalid != (fields["design.variants"] != "") {
			t.Errorf("hero %q: errors %v", c.variant, fields)
		}
		if !c.invalid && in.Design.Variants["hero"] != c.want {
			t.Errorf("hero %q kept as %q, want %q", c.variant, in.Design.Variants["hero"], c.want)
		}
	}
}

func TestValidateHeroEmptyIsValid(t *testing.T) {
	// Nothing configured: the split cover builds itself from the rest of the site
	in := domain.InstitutionSite{Hero: &domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "image"}}}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("an empty split cover must be valid: %v", fields)
	}
	if len(in.Hero.Slides) != 0 {
		t.Errorf("empty slides not dropped: %+v", in.Hero.Slides)
	}
}

func TestValidateHeroCleans(t *testing.T) {
	in := domain.InstitutionSite{Hero: &domain.SiteHero{
		Promo:      domain.SiteHeroPromo{Enabled: true, Label: " PROMOCIÓN   MATRÍCULA ", OldValue: "S/ 250", Value: " S/ 150 ", Note: "Reserva hoy"},
		PrimaryCTA: domain.SiteHeroCTA{Label: " Matricúlate hoy ", Href: " #matricula ", Icon: "pen"},
		Slides: []domain.SiteHeroSlide{
			{Kind: "video", URL: "https://cdn.example.com/tour.mp4", PosterURL: "https://cdn.example.com/tour.jpg"},
			{Kind: "image", URL: "https://cdn.example.com/aula.jpg", Alt: "Estudiantes en clase", PosterURL: "https://cdn.example.com/x.jpg"},
		},
	}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	h := in.Hero
	if h.Promo.Label != "PROMOCIÓN MATRÍCULA" || h.Promo.Value != "S/ 150" || h.PrimaryCTA.Href != "#matricula" || h.PrimaryCTA.Label != "Matricúlate hoy" {
		t.Errorf("texts not cleaned: %+v", h)
	}
	if h.Slides[1].PosterURL != "" {
		t.Error("an image keeps no poster")
	}
	for _, href := range []string{"/", "/contact", "/auth/signin", "#matricula", "https://wa.me/51987654321"} {
		ok := domain.InstitutionSite{Hero: &domain.SiteHero{PrimaryCTA: domain.SiteHeroCTA{Href: href}}}
		if fields := validateSite(&ok); len(fields) > 0 {
			t.Errorf("href %q must be accepted: %v", href, fields)
		}
	}
}

func TestValidateHeroRejects(t *testing.T) {
	for _, href := range []string{"javascript:alert(1)", "JAVASCRIPT:alert(1)", "data:text/html,<script>alert(1)</script>", "//evil.example",
		`/\evil.example`, "http://inseguro.example", "contact", "#a b", "vbscript:x"} {
		in := domain.InstitutionSite{Hero: &domain.SiteHero{PrimaryCTA: domain.SiteHeroCTA{Href: href}}}
		if fields := validateSite(&in); fields["hero.primaryCta"] == "" {
			t.Errorf("href %q must be rejected", href)
		}
	}
	cases := []struct {
		name  string
		hero  domain.SiteHero
		field string
	}{
		{"promo without value", domain.SiteHero{Promo: domain.SiteHeroPromo{Enabled: true, Label: "PROMO"}}, "hero.promo"},
		{"promo too long", domain.SiteHero{Promo: domain.SiteHeroPromo{Value: strings.Repeat("9", 31)}}, "hero.promo"},
		{"cta icon", domain.SiteHero{PrimaryCTA: domain.SiteHeroCTA{Icon: "rocket"}}, "hero.primaryCta"},
		{"cta label", domain.SiteHero{PrimaryCTA: domain.SiteHeroCTA{Label: strings.Repeat("x", 41)}}, "hero.primaryCta"},
		{"slide kind", domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "iframe", URL: "https://x.example/a"}}}, "hero.slides"},
		{"slide javascript", domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "video", URL: "javascript:alert(1)"}}}, "hero.slides"},
		{"slide data", domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "image", URL: "data:image/png;base64,AAAA", Alt: "x"}}}, "hero.slides"},
		{"slide http", domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "image", URL: "http://x.example/a.jpg", Alt: "x"}}}, "hero.slides"},
		{"image without alt", domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "image", URL: "https://x.example/a.jpg"}}}, "hero.slides"},
		{"poster http", domain.SiteHero{Slides: []domain.SiteHeroSlide{{Kind: "video", URL: "https://x.example/a.mp4", PosterURL: "http://x.example/p.jpg"}}}, "hero.slides"},
		{"four slides", domain.SiteHero{Slides: []domain.SiteHeroSlide{
			{Kind: "video", URL: "https://x.example/1.mp4"}, {Kind: "video", URL: "https://x.example/2.mp4"},
			{Kind: "video", URL: "https://x.example/3.mp4"}, {Kind: "video", URL: "https://x.example/4.mp4"},
		}}, "hero.slides"},
	}
	for _, c := range cases {
		hero := c.hero
		in := domain.InstitutionSite{Hero: &hero}
		if fields := validateSite(&in); fields[c.field] == "" {
			t.Errorf("%s: want error on %s, got %v", c.name, c.field, fields)
		}
	}
}

func TestKeepPlatformLookKeepsHeroContent(t *testing.T) {
	// Dirección saves: the cover type (design) and the brand stay as stored, the split cover's content is theirs
	stored := domain.InstitutionSite{LogoURL: "https://cdn.example/escudo.png", PrimaryColor: "#0b1a93", AccentColor: "#f0a020",
		Design: &domain.SiteDesign{Variants: map[string]string{"hero": "split_showcase"}}}
	in := domain.InstitutionSite{LogoURL: "https://evil.example/x.png", PrimaryColor: "#000000",
		Design: &domain.SiteDesign{Style: "minimal", Variants: map[string]string{"hero": "cover"}},
		Hero:   &domain.SiteHero{Promo: domain.SiteHeroPromo{Enabled: true, Value: "S/ 150"}}}
	keepPlatformLook(&in, stored)
	if in.Design != nil {
		t.Fatalf("design must be dropped (nil keeps the stored one): %+v", in.Design)
	}
	if in.LogoURL != stored.LogoURL || in.PrimaryColor != stored.PrimaryColor || in.AccentColor != stored.AccentColor {
		t.Fatalf("brand not kept: %+v", in)
	}
	if in.Hero == nil || in.Hero.Promo.Value != "S/ 150" {
		t.Fatalf("hero content must be kept: %+v", in.Hero)
	}
}

func TestValidateSiteHeroSubtitleKeepsLines(t *testing.T) {
	in := domain.InstitutionSite{HeroSubtitle: "\r\n  Educación  Básica Alternativa \r\n\r\n\r\n  Ciclo   Avanzado\n1.° a 4.° grado  \n\n", HeroTitle: "a\nb"}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	if want := "Educación Básica Alternativa\n\nCiclo Avanzado\n1.° a 4.° grado"; in.HeroSubtitle != want {
		t.Errorf("subtitle = %q, want %q", in.HeroSubtitle, want)
	}
	if in.HeroTitle != "a b" {
		t.Errorf("other texts stay on one line: %q", in.HeroTitle)
	}
	long := domain.InstitutionSite{HeroSubtitle: strings.Repeat("x\n", 151)}
	if fields := validateSite(&long); fields["heroSubtitle"] == "" {
		t.Fatalf("the line breaks count toward the 300 characters: %v", fields)
	}
}

func TestValidateHeroExtendedAndYouTube(t *testing.T) {
	in := domain.InstitutionSite{Hero: &domain.SiteHero{
		Layout: domain.SiteHeroLayout{
			Align: "center", TitleGradient: "full", HighlightStyle: "solid", HideBadge: false,
			TitleSize: "large", SubtitleSize: "lg", FontStyle: "editorial", CTASize: "lg",
		},
		FeatureLine: domain.SiteHeroLine{Enabled: true, Icon: "laptop", Text: "  Estudia   *100% virtual*  "},
		TrustLine:   domain.SiteHeroLine{Enabled: true, Icon: "landmark", Text: "Autorizado por el *MINEDU*"},
		Promo: domain.SiteHeroPromo{
			Enabled: true, Label: "PROMOCIÓN", OldValue: "S/ 40.00", Value: "S/ 29.90", Note: "Reserva hoy",
			Icon: "tag", Tone: "warm", NoteStyle: "text",
		},
		PrimaryCTA: domain.SiteHeroCTA{Label: "Matricúlate hoy", Href: "#matricula", Icon: "graduation"},
		SecondaryCTA: domain.SiteHeroSecondaryCTA{
			Kind: "whatsapp", Label: "WhatsApp", Style: "whatsapp",
		},
		Media: domain.SiteHeroMediaConfig{
			ControlsMode: "dock", LogoPosition: "top_right", Radius: "lg",
		},
		Slides: []domain.SiteHeroSlide{
			{Kind: "video", URL: "https://youtu.be/dQw4w9WgXcQ", Caption: "  Termina tu secundaria  "},
			{Kind: "youtube", URL: "https://www.youtube.com/shorts/abcdefghijk", Alt: "Shorts"},
		},
	}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("expected valid extended hero, got errors: %v", fields)
	}
	if in.Hero.Slides[0].Kind != "youtube" || in.Hero.Slides[0].URL != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Errorf("youtube auto-upgrade/normalization failed: %+v", in.Hero.Slides[0])
	}
	if in.Hero.Slides[1].URL != "https://www.youtube.com/watch?v=abcdefghijk" {
		t.Errorf("youtube shorts normalization failed: %+v", in.Hero.Slides[1])
	}
	if in.Hero.FeatureLine.Text != "Estudia *100% virtual*" || in.Hero.Slides[0].Caption != "Termina tu secundaria" {
		t.Errorf("text cleaning failed: %+v", in.Hero)
	}

	// Rejections
	bad := domain.InstitutionSite{Hero: &domain.SiteHero{
		Layout:       domain.SiteHeroLayout{Align: "right"},
		FeatureLine:  domain.SiteHeroLine{Enabled: true, Text: ""},
		Promo:        domain.SiteHeroPromo{Enabled: true, Value: "S/ 20", Tone: "neon"},
		SecondaryCTA: domain.SiteHeroSecondaryCTA{Kind: "custom", Label: "Ir", Href: ""},
		Media:        domain.SiteHeroMediaConfig{ControlsMode: "floating"},
		Slides:       []domain.SiteHeroSlide{{Kind: "youtube", URL: "https://vimeo.com/123456"}},
	}}
	fields := validateSite(&bad)
	for _, k := range []string{"hero.layout", "hero.lines", "hero.promo", "hero.secondaryCta", "hero.media", "hero.slides"} {
		if fields[k] == "" {
			t.Errorf("expected error on %s, got %v", k, fields)
		}
	}
	badRadius := domain.InstitutionSite{Hero: &domain.SiteHero{Media: domain.SiteHeroMediaConfig{Radius: "pill"}}}
	if fields := validateSite(&badRadius); fields["hero.media"] == "" {
		t.Errorf("expected error on invalid media.radius, got %v", fields)
	}
}

func TestValidateBackgroundPixelRadiiAndHeadlinePattern(t *testing.T) {
	ok := domain.InstitutionSite{
		HeroBadge: "Educación *moderna* · Ayacucho",
		HeroTitle: "Educación *integral* e internacionalización 2026",
		Design: &domain.SiteDesign{
			Style:         "modern",
			SectionRadius: "22px",
			Variants:      map[string]string{"background": "dots", "hero": "split_showcase"},
		},
		Hero: &domain.SiteHero{
			Media: domain.SiteHeroMediaConfig{Radius: "28px"},
		},
	}
	if fields := validateSite(&ok); len(fields) > 0 {
		t.Fatalf("expected valid background/px radii/headline, got errors: %v", fields)
	}

	bad := domain.InstitutionSite{
		HeroBadge: "AAAAA",
		HeroTitle: "aaaaaaaaaaaaaaaaaaaa",
		Design: &domain.SiteDesign{
			Style:         "modern",
			SectionRadius: "41px",
			Variants:      map[string]string{"background": "stars"},
		},
		Hero: &domain.SiteHero{
			Media: domain.SiteHeroMediaConfig{Radius: "60px"},
		},
	}
	fields := validateSite(&bad)
	for _, k := range []string{"heroBadge", "heroTitle", "design.sectionRadius", "design.variants", "hero.media"} {
		if fields[k] == "" {
			t.Errorf("expected error on %s, got %v", k, fields)
		}
	}
}

func TestVividStyleAndPlatformBlock(t *testing.T) {
	in := domain.InstitutionSite{
		Design:   &domain.SiteDesign{Style: "vivid", Order: []string{"benefits", "platform"}},
		Sections: &domain.SiteSections{Platform: domain.SiteSection{Enabled: true, Items: []domain.SiteSectionItem{{Key: "class", Title: "Clases"}}}},
	}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	if in.Design.Order[0] != "benefits" || in.Design.Order[1] != "platform" {
		t.Errorf("a chosen place must stay: %v", in.Design.Order)
	}
	in.Sections.Platform.Items[0].Key = "flashcards"
	if fields := validateSite(&in); fields["sections.platform"] == "" {
		t.Error("an unknown sample screen must be rejected")
	}
}

func TestCheckSiteVideo(t *testing.T) {
	mp4 := append([]byte{0, 0, 0, 24}, []byte("ftypisom\x00\x00\x02\x00isommp41")...)
	if err := checkSiteVideo(mp4); err != nil {
		t.Errorf("mp4 rejected: %v", err)
	}
	for name, data := range map[string][]byte{"empty": nil, "html": []byte("<html><script>"), "png": []byte("\x89PNG\r\n\x1a\n")} {
		if err := checkSiteVideo(data); err != domain.ErrSiteVideoType {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if err := checkSiteVideo(append(mp4, make([]byte, domain.MaxSiteVideoBytes)...)); err != domain.ErrSiteVideoSize {
		t.Errorf("oversize: got %v", err)
	}
}

func TestValidateSiteSocialLinks(t *testing.T) {
	ok := domain.InstitutionSite{FacebookURL: " https://www.facebook.com/ceba ", InstagramURL: "https://instagram.com/ceba",
		YouTubeURL: "https://www.youtube.com/@ceba", TikTokURL: "https://www.tiktok.com/@ceba"}
	if fields := validateSite(&ok); len(fields) != 0 || ok.FacebookURL != "https://www.facebook.com/ceba" {
		t.Fatalf("fields = %v, facebook = %q", fields, ok.FacebookURL)
	}
	bad := domain.InstitutionSite{FacebookURL: "https://facebook.com.evil.example/ceba", InstagramURL: "http://instagram.com/ceba",
		YouTubeURL: "https://notyoutube.com/@ceba", TikTokURL: "@ceba"}
	fields := validateSite(&bad)
	for _, f := range []string{"facebookUrl", "instagramUrl", "youtubeUrl", "tiktokUrl"} {
		if fields[f] == "" {
			t.Errorf("%s accepted", f)
		}
	}
}

func TestValidateHeroLayoutOrderPositionAndSizes(t *testing.T) {
	in := domain.InstitutionSite{
		Hero: &domain.SiteHero{
			Layout: domain.SiteHeroLayout{
				MediaPosition: "left",
				FrameStyle:    "subtle",
				SectionSize:   "sm",
				MediaSize:     "lg",
				CTASize:       "sm",
				ContentOrder:  []string{"promo", "title"},
			},
		},
	}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("expected valid layout order/position/sizes, got %v", fields)
	}
	wantOrder := []string{"promo", "title", "badge", "subtitle", "lines", "highlights", "ctas"}
	if len(in.Hero.Layout.ContentOrder) != len(wantOrder) {
		t.Fatalf("expected normalized ContentOrder len %d, got %v", len(wantOrder), in.Hero.Layout.ContentOrder)
	}
	for i, w := range wantOrder {
		if in.Hero.Layout.ContentOrder[i] != w {
			t.Errorf("ContentOrder[%d] = %q, want %q", i, in.Hero.Layout.ContentOrder[i], w)
		}
	}

	badFrame := domain.InstitutionSite{Hero: &domain.SiteHero{Layout: domain.SiteHeroLayout{FrameStyle: "neon"}}}
	if fields := validateSite(&badFrame); fields["hero.layout"] == "" {
		t.Errorf("expected error on invalid frameStyle, got %v", fields)
	}
	badOrder := domain.InstitutionSite{Hero: &domain.SiteHero{Layout: domain.SiteHeroLayout{ContentOrder: []string{"unknown"}}}}
	if fields := validateSite(&badOrder); fields["hero.layout"] == "" {
		t.Errorf("expected error on invalid contentOrder block, got %v", fields)
	}
}

func TestValidateHeroMediaAlign(t *testing.T) {
	ok := domain.InstitutionSite{
		Hero: &domain.SiteHero{
			Layout: domain.SiteHeroLayout{MediaAlign: "offset:28px"},
		},
	}
	if fields := validateSite(&ok); len(fields) > 0 {
		t.Fatalf("expected valid offset mediaAlign, got %v", fields)
	}
	okPreset := domain.InstitutionSite{
		Hero: &domain.SiteHero{
			Layout: domain.SiteHeroLayout{MediaAlign: "title"},
		},
	}
	if fields := validateSite(&okPreset); len(fields) > 0 {
		t.Fatalf("expected valid preset mediaAlign, got %v", fields)
	}
	bad := domain.InstitutionSite{
		Hero: &domain.SiteHero{
			Layout: domain.SiteHeroLayout{MediaAlign: "offset:300px"},
		},
	}
	if fields := validateSite(&bad); fields["hero.layout"] == "" {
		t.Errorf("expected error on out-of-range mediaAlign, got %v", fields)
	}
}

func TestValidateStructureArchitectureItemsAndVariant(t *testing.T) {
	in := domain.InstitutionSite{
		Design: &domain.SiteDesign{
			Variants: map[string]string{"structure": "architecture"},
		},
		Sections: &domain.SiteSections{
			Structure: domain.SiteSection{
				Enabled: true,
				Title:   "Ciclos y *grados*",
				Items: []domain.SiteSectionItem{
					{Key: "root", Title: "  Año académico 2027  ", Text: "EBA – Ciclo Avanzado"},
					{Key: "period", Title: "Periodo promocional I", Text: "  Marzo – Julio\n- Primer grado\n- Segundo grado  "},
					{Key: "curriculum_heading", Title: "Organización curricular por grado"},
					{Key: "field_science", Title: "Campo del conocimiento: Ciencias", Text: "- Matemática\n- Ciencia, Tecnología y Salud"},
					{Key: "unit_heading", Title: "Dentro de cada área curricular"},
					{Key: "unit_box", Title: "Unidades de aprendizaje", Text: "(organizadas y dosificadas)"},
					{Key: "components_heading", Title: "Componentes de cada unidad"},
					{Key: "component_material", Title: "Material educativo", Text: "(fichas propias)"},
				},
			},
		},
	}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected validation errors: %v", fields)
	}
	if in.Design.Variants["structure"] != "architecture" {
		t.Errorf("structure variant not kept: %v", in.Design.Variants)
	}
	if in.Sections.Structure.Items[0].Title != "Año académico 2027" {
		t.Errorf("root title not trimmed: %q", in.Sections.Structure.Items[0].Title)
	}
	if want := "Marzo – Julio\n- Primer grado\n- Segundo grado"; in.Sections.Structure.Items[1].Text != want {
		t.Errorf("period text must preserve line breaks: got %q, want %q", in.Sections.Structure.Items[1].Text, want)
	}

	// Reject unknown key, missing title, oversized title, oversized text and > 24 items
	tooMany := make([]domain.SiteSectionItem, 25)
	for i := range tooMany {
		tooMany[i] = domain.SiteSectionItem{Key: "period", Title: "Periodo"}
	}
	cases := []struct {
		name  string
		items []domain.SiteSectionItem
	}{
		{"unknown key", []domain.SiteSectionItem{{Key: "unknown", Title: "X"}}},
		{"empty title", []domain.SiteSectionItem{{Key: "root", Text: "Sin título"}}},
		{"title over 100", []domain.SiteSectionItem{{Key: "root", Title: strings.Repeat("a", 101)}}},
		{"text over 500", []domain.SiteSectionItem{{Key: "field_science", Title: "Ciencias", Text: strings.Repeat("a", 501)}}},
		{"more than 24 items", tooMany},
	}
	for _, c := range cases {
		bad := domain.InstitutionSite{Sections: &domain.SiteSections{Structure: domain.SiteSection{Enabled: true, Items: c.items}}}
		if fields := validateSite(&bad); fields["sections.structure"] == "" {
			t.Errorf("%s: expected error on sections.structure, got %v", c.name, fields)
		}
	}
}
