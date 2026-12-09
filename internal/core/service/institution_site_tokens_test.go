package service

import (
	"encoding/json"
	"strings"
	"testing"

	"api/internal/core/domain"
)

// A design saved before the tokens existed keeps no tokens and no level: the public site renders as before
func TestDesignTokensMissingStayMissing(t *testing.T) {
	d := &domain.SiteDesign{}
	fields := map[string]string{}
	normalizeDesign(d, fields)
	if len(fields) != 0 || d.Tokens != nil || d.CustomizationLevel != "" {
		t.Fatalf("want nothing new, got tokens=%+v level=%q fields=%v", d.Tokens, d.CustomizationLevel, fields)
	}
	raw, _ := json.Marshal(d)
	if strings.Contains(string(raw), "tokens") || strings.Contains(string(raw), "customizationLevel") {
		t.Fatalf("stored JSON must stay compact: %s", raw)
	}
}

// Valid values are trimmed and lowercased; inherit and empty groups are dropped
func TestDesignTokensNormalize(t *testing.T) {
	d := &domain.SiteDesign{CustomizationLevel: " basic ", Tokens: &domain.SiteDesignTokens{
		Colors:     &domain.SiteColorTokens{Background: " #FFFAF5 ", TextPrimary: "inherit"},
		Typography: &domain.SiteTypographyTokens{FontFamily: "editorial", HeadingScale: "inherit"},
		Spacing:    &domain.SiteSpacingTokens{SectionSpacing: "inherit"},
		Surface:    &domain.SiteSurfaceTokens{},
	}}
	fields := map[string]string{}
	normalizeDesign(d, fields)
	if len(fields) != 0 {
		t.Fatalf("unexpected errors %v", fields)
	}
	if d.CustomizationLevel != "basic" || d.Tokens.Colors.Background != "#fffaf5" || d.Tokens.Colors.TextPrimary != "" {
		t.Fatalf("not normalized: %+v %+v", d.CustomizationLevel, d.Tokens.Colors)
	}
	if d.Tokens.Typography.FontFamily != "editorial" || d.Tokens.Spacing != nil || d.Tokens.Surface != nil {
		t.Fatalf("empty groups must be dropped: %+v", d.Tokens)
	}
}

// A design whose tokens are all empty stores no tokens at all
func TestDesignTokensAllEmptyDropped(t *testing.T) {
	d := &domain.SiteDesign{Tokens: &domain.SiteDesignTokens{Colors: &domain.SiteColorTokens{Error: "inherit"}}}
	normalizeDesign(d, map[string]string{})
	if d.Tokens != nil {
		t.Fatalf("want nil tokens, got %+v", d.Tokens)
	}
}

// Anything outside the closed catalogs or the #rrggbb format is rejected under its group
func TestDesignTokensReject(t *testing.T) {
	d := &domain.SiteDesign{CustomizationLevel: "expert", Tokens: &domain.SiteDesignTokens{
		Colors:     &domain.SiteColorTokens{Background: "red;}body{display:none"},
		Typography: &domain.SiteTypographyTokens{FontFamily: "Comic Sans"},
		Spacing:    &domain.SiteSpacingTokens{ContainerWidth: "100vw"},
		Surface:    &domain.SiteSurfaceTokens{ZIndexStrategy: "9999"},
	}}
	fields := map[string]string{}
	normalizeDesign(d, fields)
	for _, k := range []string{"design.customizationLevel", "design.tokens.colors", "design.tokens.typography", "design.tokens.spacing", "design.tokens.surface"} {
		if fields[k] == "" {
			t.Errorf("want error on %s, got %v", k, fields)
		}
	}
}

// Dirección (not superadmin) never changes the tokens nor the level: the whole design is dropped and the stored one stays
func TestKeepPlatformLookDropsTokens(t *testing.T) {
	stored := domain.InstitutionSite{Design: &domain.SiteDesign{CustomizationLevel: "advanced"}}
	in := domain.InstitutionSite{Design: &domain.SiteDesign{CustomizationLevel: "basic",
		Tokens: &domain.SiteDesignTokens{Colors: &domain.SiteColorTokens{Background: "#000000"}}}}
	keepPlatformLook(&in, stored)
	if in.Design != nil {
		t.Fatalf("design must be dropped for dirección: %+v", in.Design)
	}
}
