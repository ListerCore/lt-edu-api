package grpc

import (
	"api/internal/adapter/inbound/grpc/gen/institutionv1"
	"api/internal/core/domain"
)

// Mapping of design.sectionStyles (visual editor of the home blocks) between the wire and the domain; the service
// validates and normalizes the values

func toSectionStyles(in map[string]domain.SiteSectionStyle) map[string]*institutionv1.SiteSectionStyle {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]*institutionv1.SiteSectionStyle, len(in))
	for key, s := range in {
		out[key] = &institutionv1.SiteSectionStyle{
			Align: s.Align, Width: s.Width, Padding: s.Padding, Gap: s.Gap,
			MediaMode: s.MediaMode, MediaPosition: s.MediaPosition, IconStyle: s.IconStyle, IconShape: s.IconShape, IconSize: s.IconSize,
			ImageAspect: s.ImageAspect, ImageFit: s.ImageFit, ImageRadius: s.ImageRadius,
			TitleSize: s.TitleSize, TitleWeight: s.TitleWeight, SubtitleSize: s.SubtitleSize, BodySize: s.BodySize,
			Background: s.Background, BackgroundColor: s.BackgroundColor, CardBackground: s.CardBackground, CardBackgroundColor: s.CardBackgroundColor,
			TextColor: s.TextColor, MutedColor: s.MutedColor, AccentColor: s.AccentColor,
			CardRadius: s.CardRadius, Border: s.Border, Shadow: s.Shadow,
			Desktop: toSectionResponsive(s.Desktop), Tablet: toSectionResponsive(s.Tablet), Mobile: toSectionResponsive(s.Mobile),
		}
	}
	return out
}

func toSectionResponsive(r *domain.SiteSectionResponsive) *institutionv1.SiteSectionResponsive {
	if r == nil {
		return nil
	}
	return &institutionv1.SiteSectionResponsive{Columns: r.Columns, Align: r.Align, Media: r.Media, Padding: r.Padding}
}

func fromSectionStyles(in map[string]*institutionv1.SiteSectionStyle) map[string]domain.SiteSectionStyle {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]domain.SiteSectionStyle, len(in))
	for key, s := range in {
		if s == nil {
			continue
		}
		out[key] = domain.SiteSectionStyle{
			Align: s.GetAlign(), Width: s.GetWidth(), Padding: s.GetPadding(), Gap: s.GetGap(),
			MediaMode: s.GetMediaMode(), MediaPosition: s.GetMediaPosition(), IconStyle: s.GetIconStyle(), IconShape: s.GetIconShape(), IconSize: s.GetIconSize(),
			ImageAspect: s.GetImageAspect(), ImageFit: s.GetImageFit(), ImageRadius: s.GetImageRadius(),
			TitleSize: s.GetTitleSize(), TitleWeight: s.GetTitleWeight(), SubtitleSize: s.GetSubtitleSize(), BodySize: s.GetBodySize(),
			Background: s.GetBackground(), BackgroundColor: s.GetBackgroundColor(), CardBackground: s.GetCardBackground(), CardBackgroundColor: s.GetCardBackgroundColor(),
			TextColor: s.GetTextColor(), MutedColor: s.GetMutedColor(), AccentColor: s.GetAccentColor(),
			CardRadius: s.GetCardRadius(), Border: s.GetBorder(), Shadow: s.GetShadow(),
			Desktop: fromSectionResponsive(s.GetDesktop()), Tablet: fromSectionResponsive(s.GetTablet()), Mobile: fromSectionResponsive(s.GetMobile()),
		}
	}
	return out
}

func fromSectionResponsive(r *institutionv1.SiteSectionResponsive) *domain.SiteSectionResponsive {
	if r == nil {
		return nil
	}
	return &domain.SiteSectionResponsive{Columns: r.GetColumns(), Align: r.GetAlign(), Media: r.GetMedia(), Padding: r.GetPadding()}
}
