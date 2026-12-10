package grpc

import (
	institutionv1 "api/internal/adapter/inbound/grpc/gen/institutionv1"
	"api/internal/core/domain"
)

// Mapping of the "Nosotros" page and the header (design.about, design.header); nil both ways means "never configured"

func toAboutItems(in []domain.SiteAboutItem) []*institutionv1.SiteAboutItem {
	out := make([]*institutionv1.SiteAboutItem, 0, len(in))
	for _, it := range in {
		out = append(out, &institutionv1.SiteAboutItem{Title: it.Title, Text: it.Text, Value: it.Value, Icon: it.Icon, ImageUrl: it.ImageURL, Href: it.Href, Tag: it.Tag})
	}
	return out
}

func fromAboutItems(in []*institutionv1.SiteAboutItem) []domain.SiteAboutItem {
	out := make([]domain.SiteAboutItem, 0, len(in))
	for _, it := range in {
		out = append(out, domain.SiteAboutItem{Title: it.GetTitle(), Text: it.GetText(), Value: it.GetValue(), Icon: it.GetIcon(), ImageURL: it.GetImageUrl(), Href: it.GetHref(), Tag: it.GetTag()})
	}
	return out
}

func toSiteAboutPage(a *domain.SiteAboutPage) *institutionv1.SiteAboutPage {
	if a == nil {
		return nil
	}
	sections := make([]*institutionv1.SiteAboutSection, 0, len(a.Sections))
	for _, s := range a.Sections {
		out := &institutionv1.SiteAboutSection{
			Kind: s.Kind, Enabled: s.Enabled, NavLabel: s.NavLabel, Eyebrow: s.Eyebrow, Title: s.Title, Subtitle: s.Subtitle, Body: s.Body,
			ImageUrl: s.ImageURL, Items: toAboutItems(s.Items), CtaLabel: s.CTALabel, CtaHref: s.CTAHref, SecondaryCtaLabel: s.SecondaryCTALabel, SecondaryCtaHref: s.SecondaryCTAHref,
			Lead: s.Lead, Bullets: s.Bullets, SideTitle: s.SideTitle, SideItems: toAboutItems(s.SideItems), Tone: s.Tone,
		}
		if c := s.ImageCaption; c != nil {
			out.ImageCaption = &institutionv1.SiteAboutImageCaption{Tag: c.Tag, Title: c.Title, Text: c.Text, Badge: c.Badge, BadgeNote: c.BadgeNote}
		}
		if f := s.Feature; f != nil {
			out.Feature = &institutionv1.SiteAboutFeature{Eyebrow: f.Eyebrow, Title: f.Title, Text: f.Text, Bullets: f.Bullets, LinkLabel: f.LinkLabel, LinkHref: f.LinkHref}
		}
		sections = append(sections, out)
	}
	return &institutionv1.SiteAboutPage{
		Enabled: a.Enabled, NavLabel: a.NavLabel, Badge: a.Badge, Title: a.Title, Subtitle: a.Subtitle, ImageUrl: a.ImageURL,
		Sections: sections, ShowSubnav: a.ShowSubnav, Kicker: a.Kicker, Stats: toAboutItems(a.Stats),
		CtaLabel: a.CTALabel, CtaHref: a.CTAHref, SecondaryCtaLabel: a.SecondaryCTALabel, SecondaryCtaHref: a.SecondaryCTAHref,
		PeopleImages: a.PeopleImages, PeopleCaption: a.PeopleCaption, SubnavActions: toAboutItems(a.SubnavActions),
	}
}

func fromSiteAboutPage(a *institutionv1.SiteAboutPage) *domain.SiteAboutPage {
	if a == nil {
		return nil
	}
	sections := make([]domain.SiteAboutSection, 0, len(a.GetSections()))
	for _, s := range a.GetSections() {
		out := domain.SiteAboutSection{
			Kind: s.GetKind(), Enabled: s.GetEnabled(), NavLabel: s.GetNavLabel(), Eyebrow: s.GetEyebrow(), Title: s.GetTitle(), Subtitle: s.GetSubtitle(), Body: s.GetBody(),
			ImageURL: s.GetImageUrl(), Items: fromAboutItems(s.GetItems()), CTALabel: s.GetCtaLabel(), CTAHref: s.GetCtaHref(), SecondaryCTALabel: s.GetSecondaryCtaLabel(), SecondaryCTAHref: s.GetSecondaryCtaHref(),
			Lead: s.GetLead(), Bullets: s.GetBullets(), SideTitle: s.GetSideTitle(), SideItems: fromAboutItems(s.GetSideItems()), Tone: s.GetTone(),
		}
		if c := s.GetImageCaption(); c != nil {
			out.ImageCaption = &domain.SiteAboutImageCaption{Tag: c.GetTag(), Title: c.GetTitle(), Text: c.GetText(), Badge: c.GetBadge(), BadgeNote: c.GetBadgeNote()}
		}
		if f := s.GetFeature(); f != nil {
			out.Feature = &domain.SiteAboutFeature{Eyebrow: f.GetEyebrow(), Title: f.GetTitle(), Text: f.GetText(), Bullets: f.GetBullets(), LinkLabel: f.GetLinkLabel(), LinkHref: f.GetLinkHref()}
		}
		sections = append(sections, out)
	}
	return &domain.SiteAboutPage{
		Enabled: a.GetEnabled(), NavLabel: a.GetNavLabel(), Badge: a.GetBadge(), Title: a.GetTitle(), Subtitle: a.GetSubtitle(), ImageURL: a.GetImageUrl(),
		Sections: sections, ShowSubnav: a.GetShowSubnav(), Kicker: a.GetKicker(), Stats: fromAboutItems(a.GetStats()),
		CTALabel: a.GetCtaLabel(), CTAHref: a.GetCtaHref(), SecondaryCTALabel: a.GetSecondaryCtaLabel(), SecondaryCTAHref: a.GetSecondaryCtaHref(),
		PeopleImages: a.GetPeopleImages(), PeopleCaption: a.GetPeopleCaption(), SubnavActions: fromAboutItems(a.GetSubnavActions()),
	}
}

func toSiteHeaderStyle(h *domain.SiteHeaderStyle) *institutionv1.SiteHeaderStyle {
	if h == nil {
		return nil
	}
	return &institutionv1.SiteHeaderStyle{NavOrder: h.NavOrder, NavHidden: h.NavHidden, ButtonBg: h.ButtonBg, ButtonText: h.ButtonText, SecondaryBg: h.SecondaryBg, SecondaryText: h.SecondaryText}
}

func toSiteGradientMarks(g *domain.SiteGradientMarks) *institutionv1.SiteGradientMarks {
	if g == nil {
		return nil
	}
	return &institutionv1.SiteGradientMarks{Palette: g.Palette, Shape: g.Shape, Direction: g.Direction, CustomFrom: g.CustomFrom, CustomVia: g.CustomVia, CustomTo: g.CustomTo}
}

func fromSiteGradientMarks(g *institutionv1.SiteGradientMarks) *domain.SiteGradientMarks {
	if g == nil {
		return nil
	}
	return &domain.SiteGradientMarks{Palette: g.GetPalette(), Shape: g.GetShape(), Direction: g.GetDirection(), CustomFrom: g.GetCustomFrom(), CustomVia: g.GetCustomVia(), CustomTo: g.GetCustomTo()}
}

func fromSiteHeaderStyle(h *institutionv1.SiteHeaderStyle) *domain.SiteHeaderStyle {
	if h == nil {
		return nil
	}
	return &domain.SiteHeaderStyle{NavOrder: h.GetNavOrder(), NavHidden: h.GetNavHidden(), ButtonBg: h.GetButtonBg(), ButtonText: h.GetButtonText(), SecondaryBg: h.GetSecondaryBg(), SecondaryText: h.GetSecondaryText()}
}
