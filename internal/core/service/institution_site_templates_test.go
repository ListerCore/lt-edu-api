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

// The "Nosotros" page loses its uploaded images too (cover, round photos, blocks, cards), on a copy
func TestTemplateSiteOfDropsAboutUploads(t *testing.T) {
	media := "0123456789abcdef0123456789abcdef.webp"
	if !isSiteMediaName(media) {
		t.Skip("media name pattern changed")
	}
	about := &domain.SiteAboutPage{
		Enabled: true, Title: "Nosotros", ImageURL: media,
		PeopleImages: []string{media, "https://x/p.png"},
		Stats:        []domain.SiteAboutItem{{Title: "S", ImageURL: media}},
		Sections: []domain.SiteAboutSection{{Kind: "gallery", ImageURL: media,
			Items:     []domain.SiteAboutItem{{Title: "A", ImageURL: media}, {Title: "B", ImageURL: "https://x/b.png"}},
			SideItems: []domain.SiteAboutItem{{Title: "C", ImageURL: media}}}},
	}
	in := domain.InstitutionSite{Design: &domain.SiteDesign{About: about}}
	out := templateSiteOf(in).Design.About
	if out.ImageURL != "" || len(out.PeopleImages) != 1 || out.PeopleImages[0] != "https://x/p.png" || out.Stats[0].ImageURL != "" {
		t.Fatalf("about cover: %+v", out)
	}
	sec := out.Sections[0]
	if sec.ImageURL != "" || sec.Items[0].ImageURL != "" || sec.Items[1].ImageURL != "https://x/b.png" || sec.SideItems[0].ImageURL != "" {
		t.Fatalf("about blocks: %+v", sec)
	}
	if out.Title != "Nosotros" || !out.Enabled {
		t.Fatal("about design lost")
	}
	if about.ImageURL != media || about.PeopleImages[0] != media || about.Sections[0].Items[0].ImageURL != media || about.Sections[0].SideItems[0].ImageURL != media || about.Stats[0].ImageURL != media {
		t.Fatal("source site was changed")
	}
}
