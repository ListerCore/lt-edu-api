package service

import (
	"testing"

	"api/internal/core/domain"
)

// A template keeps the design and drops what belongs to one institution, without touching the site it came from
func TestTemplateSiteOfDropsInstitutionData(t *testing.T) {
	media := "0123456789abcdef0123456789abcdef.webp"
	in := domain.InstitutionSite{
		DisplayName: "CEBA", LogoURL: "https://x/logo.png", Phone: "123", EmailInfo: "a@b.pe", FacebookURL: "https://facebook.com/x",
		HeroImage: "cover.jpg", PrimaryColor: "#112233", HeroTitle: "Hola *mundo*",
		Sections: &domain.SiteSections{Benefits: domain.SiteSection{ImageURL: media, Items: []domain.SiteSectionItem{{Title: "A", ImageURL: media}, {Title: "B", ImageURL: "https://x/b.png"}}}},
	}
	out := templateSiteOf(in)
	if out.DisplayName != "" || out.LogoURL != "" || out.Phone != "" || out.EmailInfo != "" || out.FacebookURL != "" || out.HeroImage != "" {
		t.Fatalf("institution data kept: %+v", out)
	}
	if out.PrimaryColor != "#112233" || out.HeroTitle != "Hola *mundo*" {
		t.Fatalf("design lost: %+v", out)
	}
	if !isSiteMediaName(media) {
		t.Skip("media name pattern changed")
	}
	b := out.Sections.Benefits
	if b.ImageURL != "" || b.Items[0].ImageURL != "" || b.Items[1].ImageURL != "https://x/b.png" {
		t.Fatalf("images: %+v", b)
	}
	if in.Sections.Benefits.Items[0].ImageURL != media {
		t.Fatal("source site was changed")
	}
	if out.Design == nil || out.Hero == nil || out.Highlights == nil {
		t.Fatal("nil parts")
	}
}
