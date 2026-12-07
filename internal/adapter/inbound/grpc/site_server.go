package grpc

import (
	"context"
	"time"

	"api/internal/adapter/inbound/grpc/gen/institutionv1"
	"api/internal/core/domain"
)

func toSite(s domain.InstitutionSite) *institutionv1.Site {
	out := &institutionv1.Site{
		DisplayName: s.DisplayName, Tagline: s.Tagline, Description: s.Description, LogoUrl: s.LogoURL, HeroImage: s.HeroImage,
		HeroVideo:    s.HeroVideo,
		PrimaryColor: s.PrimaryColor, AccentColor: s.AccentColor, Phone: s.Phone, WhatsappNumber: s.WhatsAppNumber,
		WhatsappMessage: s.WhatsAppMessage, EmailInfo: s.EmailInfo, EmailSupport: s.EmailSupport, EmailPrivacy: s.EmailPrivacy,
		Address: s.Address, City: s.City, MapsUrl: s.MapsURL, HeroBadge: s.HeroBadge, HeroTitle: s.HeroTitle,
		HeroSubtitle: s.HeroSubtitle, UpdatedByName: s.UpdatedByName,
		FacebookUrl: s.FacebookURL, InstagramUrl: s.InstagramURL, YoutubeUrl: s.YouTubeURL, TiktokUrl: s.TikTokURL,
	}
	if !s.UpdatedAt.IsZero() {
		out.UpdatedAt = s.UpdatedAt.UTC().Format(time.RFC3339)
	}
	for _, h := range s.Highlights {
		out.Highlights = append(out.Highlights, &institutionv1.SiteHighlight{Title: h.Title, Text: h.Text})
	}
	if s.Sections != nil {
		out.Sections = &institutionv1.SiteSections{Saved: s.Sections.Saved, Platform: toSiteSection(s.Sections.Platform), Benefits: toSiteSection(s.Sections.Benefits),
			Modalities: toSiteSection(s.Sections.Modalities), Structure: toSiteSection(s.Sections.Structure),
			Enrollment: toSiteSection(s.Sections.Enrollment), Faq: toSiteSection(s.Sections.FAQ), Cta: toSiteSection(s.Sections.CTA)}
	}
	if s.Design != nil {
		out.Design = &institutionv1.SiteDesign{Style: s.Design.Style, Order: s.Design.Order, Variants: s.Design.Variants}
	}
	return out
}

func toSiteSection(s domain.SiteSection) *institutionv1.SiteSection {
	out := &institutionv1.SiteSection{Enabled: s.Enabled, Kicker: s.Kicker, Title: s.Title, Subtitle: s.Subtitle}
	for _, it := range s.Items {
		out.Items = append(out.Items, &institutionv1.SiteSectionItem{Key: it.Key, Title: it.Title, Text: it.Text})
	}
	return out
}

func fromSiteSection(s *institutionv1.SiteSection) domain.SiteSection {
	out := domain.SiteSection{Enabled: s.GetEnabled(), Kicker: s.GetKicker(), Title: s.GetTitle(), Subtitle: s.GetSubtitle()}
	for _, it := range s.GetItems() {
		out.Items = append(out.Items, domain.SiteSectionItem{Key: it.GetKey(), Title: it.GetTitle(), Text: it.GetText()})
	}
	return out
}

func fromSite(s *institutionv1.Site) domain.InstitutionSite {
	out := domain.InstitutionSite{
		DisplayName: s.GetDisplayName(), Tagline: s.GetTagline(), Description: s.GetDescription(), LogoURL: s.GetLogoUrl(),
		PrimaryColor: s.GetPrimaryColor(), AccentColor: s.GetAccentColor(), Phone: s.GetPhone(),
		WhatsAppNumber: s.GetWhatsappNumber(), WhatsAppMessage: s.GetWhatsappMessage(), EmailInfo: s.GetEmailInfo(),
		EmailSupport: s.GetEmailSupport(), EmailPrivacy: s.GetEmailPrivacy(), Address: s.GetAddress(), City: s.GetCity(),
		MapsURL: s.GetMapsUrl(), HeroBadge: s.GetHeroBadge(), HeroTitle: s.GetHeroTitle(), HeroSubtitle: s.GetHeroSubtitle(),
		FacebookURL: s.GetFacebookUrl(), InstagramURL: s.GetInstagramUrl(), YouTubeURL: s.GetYoutubeUrl(), TikTokURL: s.GetTiktokUrl(),
	}
	for _, h := range s.GetHighlights() {
		out.Highlights = append(out.Highlights, domain.SiteHighlight{Title: h.GetTitle(), Text: h.GetText()})
	}
	// Left out: the stored sections stay as they are
	if sec := s.GetSections(); sec != nil {
		out.Sections = &domain.SiteSections{Platform: fromSiteSection(sec.GetPlatform()), Benefits: fromSiteSection(sec.GetBenefits()), Modalities: fromSiteSection(sec.GetModalities()),
			Structure: fromSiteSection(sec.GetStructure()), Enrollment: fromSiteSection(sec.GetEnrollment()),
			FAQ: fromSiteSection(sec.GetFaq()), CTA: fromSiteSection(sec.GetCta())}
	}
	if d := s.GetDesign(); d != nil {
		out.Design = &domain.SiteDesign{Style: d.GetStyle(), Order: d.GetOrder(), Variants: d.GetVariants()}
	}
	return out
}

func (s *institutionServer) GetSite(ctx context.Context, req *institutionv1.GetSiteRequest) (*institutionv1.GetSiteResponse, error) {
	view, err := s.institution.Site(ctx, bearer(ctx), req.GetInstitutionSlug())
	if err != nil {
		return nil, s.fail("GetSite", err)
	}
	return &institutionv1.GetSiteResponse{Site: toSite(view.Site), CanEdit: view.CanEdit, CanDesign: view.CanDesign}, nil
}

func (s *institutionServer) SaveSite(ctx context.Context, req *institutionv1.SaveSiteRequest) (*institutionv1.SaveSiteResponse, error) {
	site, err := s.institution.SaveSite(ctx, bearer(ctx), req.GetInstitutionSlug(), fromSite(req.GetSite()))
	if err != nil {
		return nil, s.fail("SaveSite", err)
	}
	return &institutionv1.SaveSiteResponse{Site: toSite(site)}, nil
}

// GetPublicSite needs no session: the site is what the institution's public pages show anyway
func (s *institutionServer) GetPublicSite(ctx context.Context, req *institutionv1.GetPublicSiteRequest) (*institutionv1.GetPublicSiteResponse, error) {
	pub, err := s.institution.PublicSite(ctx, req.GetInstitutionSlug())
	if err != nil {
		return nil, s.fail("GetPublicSite", err)
	}
	out := &institutionv1.GetPublicSiteResponse{Site: toSite(pub.Site), InstitutionName: pub.Institution.Name,
		InstitutionKind: pub.Institution.Kind, AttentionModes: pub.AttentionModes}
	for _, l := range pub.Levels {
		out.Levels = append(out.Levels, &institutionv1.PublicLevel{Name: l.Name, Description: l.Description, Grades: l.Grades})
	}
	return out, nil
}
