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
		PrimaryColor: s.PrimaryColor, AccentColor: s.AccentColor, Phone: s.Phone, WhatsappNumber: s.WhatsAppNumber,
		WhatsappMessage: s.WhatsAppMessage, EmailInfo: s.EmailInfo, EmailSupport: s.EmailSupport, EmailPrivacy: s.EmailPrivacy,
		Address: s.Address, City: s.City, MapsUrl: s.MapsURL, HeroBadge: s.HeroBadge, HeroTitle: s.HeroTitle,
		HeroSubtitle: s.HeroSubtitle, UpdatedByName: s.UpdatedByName,
	}
	if !s.UpdatedAt.IsZero() {
		out.UpdatedAt = s.UpdatedAt.UTC().Format(time.RFC3339)
	}
	for _, h := range s.Highlights {
		out.Highlights = append(out.Highlights, &institutionv1.SiteHighlight{Title: h.Title, Text: h.Text})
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
	}
	for _, h := range s.GetHighlights() {
		out.Highlights = append(out.Highlights, domain.SiteHighlight{Title: h.GetTitle(), Text: h.GetText()})
	}
	return out
}

func (s *institutionServer) GetSite(ctx context.Context, req *institutionv1.GetSiteRequest) (*institutionv1.GetSiteResponse, error) {
	view, err := s.institution.Site(ctx, bearer(ctx), req.GetInstitutionSlug())
	if err != nil {
		return nil, s.fail("GetSite", err)
	}
	return &institutionv1.GetSiteResponse{Site: toSite(view.Site), CanEdit: view.CanEdit}, nil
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
	inst, site, err := s.institution.PublicSite(ctx, req.GetInstitutionSlug())
	if err != nil {
		return nil, s.fail("GetPublicSite", err)
	}
	return &institutionv1.GetPublicSiteResponse{Site: toSite(site), InstitutionName: inst.Name, InstitutionKind: inst.Kind}, nil
}
