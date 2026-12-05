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
