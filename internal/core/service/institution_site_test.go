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
		Highlights:     []domain.SiteHighlight{{Title: "a", Text: "b"}, {Title: "c", Text: "d"}, {Title: "e", Text: "f"}, {Title: "g", Text: "h"}},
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
		Style:    "institutional",
		Order:    []string{"faq", "faq", "nope", "enrollment"},
		Variants: map[string]string{"benefits": "grid", "unknown": "x", "faq": ""},
	}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	want := []string{"faq", "enrollment", "benefits", "modalities", "structure"}
	if strings.Join(in.Design.Order, ",") != strings.Join(want, ",") {
		t.Errorf("order = %v, want %v", in.Design.Order, want)
	}
	if len(in.Design.Variants) != 1 || in.Design.Variants["benefits"] != "grid" {
		t.Errorf("variants = %v", in.Design.Variants)
	}
}

func TestNormalizeDesignRejects(t *testing.T) {
	in := domain.InstitutionSite{Design: &domain.SiteDesign{Style: "neon", Variants: map[string]string{"benefits": "carousel"}}}
	fields := validateSite(&in)
	if fields["design.style"] == "" || fields["design.variants"] == "" {
		t.Fatalf("expected errors on style and variants, got %v", fields)
	}
}

func TestValidateSectionsKicker(t *testing.T) {
	in := domain.InstitutionSite{Sections: &domain.SiteSections{Benefits: domain.SiteSection{Kicker: strings.Repeat("k", 61)}}}
	if fields := validateSite(&in); fields["sections.benefits"] == "" {
		t.Fatalf("a kicker over 60 characters must be rejected: %v", fields)
	}
}
