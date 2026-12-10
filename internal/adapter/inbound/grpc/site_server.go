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
		out.Highlights = append(out.Highlights, &institutionv1.SiteHighlight{Title: h.Title, Text: h.Text, Icon: h.Icon})
	}
	if s.Sections != nil {
		out.Sections = &institutionv1.SiteSections{Saved: s.Sections.Saved, Platform: toSiteSection(s.Sections.Platform), Benefits: toSiteSection(s.Sections.Benefits),
			Modalities: toSiteSection(s.Sections.Modalities), Structure: toSiteSection(s.Sections.Structure),
			Enrollment: toSiteSection(s.Sections.Enrollment), Faq: toSiteSection(s.Sections.FAQ), Cta: toSiteSection(s.Sections.CTA)}
	}
	if s.Design != nil {
		out.Design = &institutionv1.SiteDesign{
			Style:           s.Design.Style,
			Order:           s.Design.Order,
			Variants:        s.Design.Variants,
			AnnouncementBar: toSiteAnnouncementBar(s.Design.AnnouncementBar),
			SectionRadius:   s.Design.SectionRadius,
			SectionStyles:   toSectionStyles(s.Design.SectionStyles),
			Popup:           toSitePopupStyle(s.Design.Popup),
			// Extended Design System and panel level (site_server_tokens.go)
			CustomizationLevel: s.Design.CustomizationLevel,
			Tokens:             toSiteDesignTokens(s.Design.Tokens),
			// "Nosotros" page and header (site_server_about.go)
			About:         toSiteAboutPage(s.Design.About),
			Header:        toSiteHeaderStyle(s.Design.Header),
			GradientMarks: toSiteGradientMarks(s.Design.GradientMarks),
		}
	}
	if s.Hero != nil {
		out.Hero = toSiteHero(*s.Hero)
	}
	return out
}

func toSiteHero(h domain.SiteHero) *institutionv1.SiteHero {
	out := &institutionv1.SiteHero{
		Promo: &institutionv1.SiteHeroPromo{
			Enabled: h.Promo.Enabled, Label: h.Promo.Label, OldValue: h.Promo.OldValue,
			Value: h.Promo.Value, Note: h.Promo.Note, Icon: h.Promo.Icon, Tone: h.Promo.Tone, NoteStyle: h.Promo.NoteStyle,
		},
		PrimaryCta: &institutionv1.SiteHeroCta{Label: h.PrimaryCTA.Label, Href: h.PrimaryCTA.Href, Icon: h.PrimaryCTA.Icon},
		Layout: &institutionv1.SiteHeroLayout{
			Align: h.Layout.Align, TitleGradient: h.Layout.TitleGradient,
			HideBadge: h.Layout.HideBadge, HideSubtitle: h.Layout.HideSubtitle,
			HideHighlights: h.Layout.HideHighlights, HighlightStyle: h.Layout.HighlightStyle,
			HidePrimaryCta: h.Layout.HidePrimaryCTA,
			TitleSize:      h.Layout.TitleSize, SubtitleSize: h.Layout.SubtitleSize,
			FontStyle: h.Layout.FontStyle, CtaSize: h.Layout.CTASize,
			MediaPosition: h.Layout.MediaPosition, FrameStyle: h.Layout.FrameStyle,
			SectionSize: h.Layout.SectionSize, MediaSize: h.Layout.MediaSize,
			ContentOrder: h.Layout.ContentOrder, MediaAlign: h.Layout.MediaAlign,
		},
		FeatureLine: &institutionv1.SiteHeroLine{Enabled: h.FeatureLine.Enabled, Icon: h.FeatureLine.Icon, Text: h.FeatureLine.Text},
		TrustLine:   &institutionv1.SiteHeroLine{Enabled: h.TrustLine.Enabled, Icon: h.TrustLine.Icon, Text: h.TrustLine.Text},
		SecondaryCta: &institutionv1.SiteHeroSecondaryCta{
			Hide: h.SecondaryCTA.Hide, Kind: h.SecondaryCTA.Kind, Label: h.SecondaryCTA.Label,
			Href: h.SecondaryCTA.Href, Icon: h.SecondaryCTA.Icon, Style: h.SecondaryCTA.Style,
		},
		Media: &institutionv1.SiteHeroMediaConfig{
			ControlsMode: h.Media.ControlsMode, LogoPosition: h.Media.LogoPosition,
			HideCounter: h.Media.HideCounter, HideCenterPlay: h.Media.HideCenterPlay, DisableAutoplay: h.Media.DisableAutoplay,
			Radius: h.Media.Radius,
		},
	}
	for _, sl := range h.Slides {
		out.Slides = append(out.Slides, &institutionv1.SiteHeroSlide{Kind: sl.Kind, Url: sl.URL, Alt: sl.Alt, PosterUrl: sl.PosterURL, Caption: sl.Caption})
	}
	return out
}

func fromSiteHero(h *institutionv1.SiteHero) *domain.SiteHero {
	p, c, ly, fl, tl, sec, mc := h.GetPromo(), h.GetPrimaryCta(), h.GetLayout(), h.GetFeatureLine(), h.GetTrustLine(), h.GetSecondaryCta(), h.GetMedia()
	out := &domain.SiteHero{
		Promo: domain.SiteHeroPromo{
			Enabled: p.GetEnabled(), Label: p.GetLabel(), OldValue: p.GetOldValue(), Value: p.GetValue(),
			Note: p.GetNote(), Icon: p.GetIcon(), Tone: p.GetTone(), NoteStyle: p.GetNoteStyle(),
		},
		PrimaryCTA: domain.SiteHeroCTA{Label: c.GetLabel(), Href: c.GetHref(), Icon: c.GetIcon()},
		Slides:     []domain.SiteHeroSlide{},
		Layout: domain.SiteHeroLayout{
			Align: ly.GetAlign(), TitleGradient: ly.GetTitleGradient(),
			HideBadge: ly.GetHideBadge(), HideSubtitle: ly.GetHideSubtitle(),
			HideHighlights: ly.GetHideHighlights(), HighlightStyle: ly.GetHighlightStyle(),
			HidePrimaryCTA: ly.GetHidePrimaryCta(),
			TitleSize:      ly.GetTitleSize(), SubtitleSize: ly.GetSubtitleSize(),
			FontStyle: ly.GetFontStyle(), CTASize: ly.GetCtaSize(),
			MediaPosition: ly.GetMediaPosition(), FrameStyle: ly.GetFrameStyle(),
			SectionSize: ly.GetSectionSize(), MediaSize: ly.GetMediaSize(),
			ContentOrder: ly.GetContentOrder(), MediaAlign: ly.GetMediaAlign(),
		},
		FeatureLine: domain.SiteHeroLine{Enabled: fl.GetEnabled(), Icon: fl.GetIcon(), Text: fl.GetText()},
		TrustLine:   domain.SiteHeroLine{Enabled: tl.GetEnabled(), Icon: tl.GetIcon(), Text: tl.GetText()},
		SecondaryCTA: domain.SiteHeroSecondaryCTA{
			Hide: sec.GetHide(), Kind: sec.GetKind(), Label: sec.GetLabel(),
			Href: sec.GetHref(), Icon: sec.GetIcon(), Style: sec.GetStyle(),
		},
		Media: domain.SiteHeroMediaConfig{
			ControlsMode: mc.GetControlsMode(), LogoPosition: mc.GetLogoPosition(),
			HideCounter: mc.GetHideCounter(), HideCenterPlay: mc.GetHideCenterPlay(), DisableAutoplay: mc.GetDisableAutoplay(),
			Radius: mc.GetRadius(),
		},
	}
	for _, sl := range h.GetSlides() {
		out.Slides = append(out.Slides, domain.SiteHeroSlide{
			Kind: sl.GetKind(), URL: sl.GetUrl(), Alt: sl.GetAlt(), PosterURL: sl.GetPosterUrl(), Caption: sl.GetCaption(),
		})
	}
	return out
}

func toSiteSection(s domain.SiteSection) *institutionv1.SiteSection {
	out := &institutionv1.SiteSection{Enabled: s.Enabled, Kicker: s.Kicker, Title: s.Title, Subtitle: s.Subtitle, ImageUrl: s.ImageURL}
	for _, it := range s.Items {
		out.Items = append(out.Items, &institutionv1.SiteSectionItem{Key: it.Key, Title: it.Title, Text: it.Text, ImageUrl: it.ImageURL})
	}
	return out
}

func fromSiteSection(s *institutionv1.SiteSection) domain.SiteSection {
	out := domain.SiteSection{Enabled: s.GetEnabled(), Kicker: s.GetKicker(), Title: s.GetTitle(), Subtitle: s.GetSubtitle(), ImageURL: s.GetImageUrl()}
	for _, it := range s.GetItems() {
		out.Items = append(out.Items, domain.SiteSectionItem{Key: it.GetKey(), Title: it.GetTitle(), Text: it.GetText(), ImageURL: it.GetImageUrl()})
	}
	return out
}

func toSiteAnnouncementBar(b domain.SiteAnnouncementBar) *institutionv1.SiteAnnouncementBar {
	out := &institutionv1.SiteAnnouncementBar{Enabled: b.Enabled, Items: make([]*institutionv1.SiteAnnouncementItem, 0, len(b.Items))}
	for _, it := range b.Items {
		slides := make([]*institutionv1.SiteAnnouncementSlide, 0, len(it.Slides))
		for _, sl := range it.Slides {
			slides = append(slides, &institutionv1.SiteAnnouncementSlide{
				Source: sl.Source, Text: sl.Text, MobileText: sl.MobileText, CtaLabel: sl.CTALabel, CtaHref: sl.CTAHref,
			})
		}
		out.Items = append(out.Items, &institutionv1.SiteAnnouncementItem{
			Id: it.ID, Kind: it.Kind, Source: it.Source, Badge: it.Badge, Icon: it.Icon, Text: it.Text, MobileText: it.MobileText,
			Cta:        &institutionv1.SiteAnnouncementCta{Label: it.CTA.Label, Href: it.CTA.Href, OpenInNewTab: it.CTA.OpenInNewTab, Style: it.CTA.Style},
			CouponCode: it.CouponCode, ExpiredText: it.ExpiredText,
			Progress:         &institutionv1.SiteAnnouncementProgress{Current: int32(it.Progress.Current), Target: int32(it.Progress.Target), Unit: it.Progress.Unit},
			Slides:           slides,
			Surface:          it.Surface,
			SemanticTone:     it.SemanticTone,
			BgColor:          it.BgColor,
			TextColor:        it.TextColor,
			Alignment:        it.Alignment,
			ThemeMode:        it.ThemeMode,
			Position:         it.Position,
			ScrollBehavior:   it.ScrollBehavior,
			Dismissible:      it.Dismissible,
			DismissDuration:  it.DismissDuration,
			RotationSeconds:  int32(it.RotationSeconds),
			Status:           it.Status,
			Priority:         int32(it.Priority),
			StartAt:          it.StartAt,
			EndAt:            it.EndAt,
			Timezone:         it.Timezone,
			IncludePaths:     it.IncludePaths,
			ExcludePaths:     it.ExcludePaths,
			Device:           it.Device,
			Audience:         it.Audience,
			UtmCampaign:      it.UtmCampaign,
			AllowOnProtected: it.AllowOnProtected,
		})
	}
	return out
}

func fromSiteAnnouncementBar(b *institutionv1.SiteAnnouncementBar) domain.SiteAnnouncementBar {
	if b == nil {
		return domain.SiteAnnouncementBar{Items: []domain.SiteAnnouncementItem{}}
	}
	out := domain.SiteAnnouncementBar{Enabled: b.GetEnabled(), Items: make([]domain.SiteAnnouncementItem, 0, len(b.GetItems()))}
	for _, it := range b.GetItems() {
		slides := make([]domain.SiteAnnouncementSlide, 0, len(it.GetSlides()))
		for _, sl := range it.GetSlides() {
			slides = append(slides, domain.SiteAnnouncementSlide{
				Source: sl.GetSource(), Text: sl.GetText(), MobileText: sl.GetMobileText(), CTALabel: sl.GetCtaLabel(), CTAHref: sl.GetCtaHref(),
			})
		}
		cta, prog := it.GetCta(), it.GetProgress()
		out.Items = append(out.Items, domain.SiteAnnouncementItem{
			ID: it.GetId(), Kind: it.GetKind(), Source: it.GetSource(), Badge: it.GetBadge(), Icon: it.GetIcon(), Text: it.GetText(), MobileText: it.GetMobileText(),
			CTA:        domain.SiteAnnouncementCTA{Label: cta.GetLabel(), Href: cta.GetHref(), OpenInNewTab: cta.GetOpenInNewTab(), Style: cta.GetStyle()},
			CouponCode: it.GetCouponCode(), ExpiredText: it.GetExpiredText(),
			Progress:         domain.SiteAnnouncementProgress{Current: int(prog.GetCurrent()), Target: int(prog.GetTarget()), Unit: prog.GetUnit()},
			Slides:           slides,
			Surface:          it.GetSurface(),
			SemanticTone:     it.GetSemanticTone(),
			BgColor:          it.GetBgColor(),
			TextColor:        it.GetTextColor(),
			Alignment:        it.GetAlignment(),
			ThemeMode:        it.GetThemeMode(),
			Position:         it.GetPosition(),
			ScrollBehavior:   it.GetScrollBehavior(),
			Dismissible:      it.GetDismissible(),
			DismissDuration:  it.GetDismissDuration(),
			RotationSeconds:  int(it.GetRotationSeconds()),
			Status:           it.GetStatus(),
			Priority:         int(it.GetPriority()),
			StartAt:          it.GetStartAt(),
			EndAt:            it.GetEndAt(),
			Timezone:         it.GetTimezone(),
			IncludePaths:     it.GetIncludePaths(),
			ExcludePaths:     it.GetExcludePaths(),
			Device:           it.GetDevice(),
			Audience:         it.GetAudience(),
			UtmCampaign:      it.GetUtmCampaign(),
			AllowOnProtected: it.GetAllowOnProtected(),
		})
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
		out.Highlights = append(out.Highlights, domain.SiteHighlight{Title: h.GetTitle(), Text: h.GetText(), Icon: h.GetIcon()})
	}
	// Left out: the stored sections stay as they are
	if sec := s.GetSections(); sec != nil {
		out.Sections = &domain.SiteSections{Platform: fromSiteSection(sec.GetPlatform()), Benefits: fromSiteSection(sec.GetBenefits()), Modalities: fromSiteSection(sec.GetModalities()),
			Structure: fromSiteSection(sec.GetStructure()), Enrollment: fromSiteSection(sec.GetEnrollment()),
			FAQ: fromSiteSection(sec.GetFaq()), CTA: fromSiteSection(sec.GetCta())}
	}
	if d := s.GetDesign(); d != nil {
		out.Design = &domain.SiteDesign{
			Style:           d.GetStyle(),
			Order:           d.GetOrder(),
			Variants:        d.GetVariants(),
			AnnouncementBar: fromSiteAnnouncementBar(d.GetAnnouncementBar()),
			SectionRadius:   d.GetSectionRadius(),
			SectionStyles:   fromSectionStyles(d.GetSectionStyles()),
			Popup:           fromSitePopupStyle(d.GetPopup()),
			// Extended Design System and panel level (site_server_tokens.go)
			CustomizationLevel: d.GetCustomizationLevel(),
			Tokens:             fromSiteDesignTokens(d.GetTokens()),
			// "Nosotros" page and header (site_server_about.go)
			About:         fromSiteAboutPage(d.GetAbout()),
			Header:        fromSiteHeaderStyle(d.GetHeader()),
			GradientMarks: fromSiteGradientMarks(d.GetGradientMarks()),
		}
	}
	// Left out (older panels): the stored split-cover content stays as it is
	if h := s.GetHero(); h != nil {
		out.Hero = fromSiteHero(h)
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

// The home pop-up's look; nil both ways means "never configured" (default look)
func toSitePopupStyle(p *domain.SitePopupStyle) *institutionv1.SitePopupStyle {
	if p == nil {
		return nil
	}
	return &institutionv1.SitePopupStyle{
		Variant:            p.Variant,
		BorderRadius:       int32(p.BorderRadius),
		BorderWidth:        p.BorderWidth,
		BorderStyle:        p.BorderStyle,
		BorderColor:        p.BorderColor,
		BackdropMode:       p.BackdropMode,
		BackdropBlurAmount: int32(p.BackdropBlurAmount),
		BackdropTintColor:  p.BackdropTintColor,
		BackdropOpacity:    int32(p.BackdropOpacity),
	}
}

func fromSitePopupStyle(p *institutionv1.SitePopupStyle) *domain.SitePopupStyle {
	if p == nil {
		return nil
	}
	return &domain.SitePopupStyle{
		Variant:            p.GetVariant(),
		BorderRadius:       int(p.GetBorderRadius()),
		BorderWidth:        p.GetBorderWidth(),
		BorderStyle:        p.GetBorderStyle(),
		BorderColor:        p.GetBorderColor(),
		BackdropMode:       p.GetBackdropMode(),
		BackdropBlurAmount: int(p.GetBackdropBlurAmount()),
		BackdropTintColor:  p.GetBackdropTintColor(),
		BackdropOpacity:    int(p.GetBackdropOpacity()),
	}
}
