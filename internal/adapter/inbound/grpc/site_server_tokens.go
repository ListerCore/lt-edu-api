package grpc

import (
	"api/internal/adapter/inbound/grpc/gen/institutionv1"
	"api/internal/core/domain"
)

// Mapping of the extended Design System (design.tokens) between the API messages and the domain. A nil group stays nil
// both ways, so a site that never set tokens round-trips without them

func toSiteDesignTokens(t *domain.SiteDesignTokens) *institutionv1.SiteDesignTokens {
	if t == nil {
		return nil
	}
	out := &institutionv1.SiteDesignTokens{}
	if c := t.Colors; c != nil {
		out.Colors = &institutionv1.SiteColorTokens{Secondary: c.Secondary, Background: c.Background, Surface: c.Surface, TextPrimary: c.TextPrimary,
			TextSecondary: c.TextSecondary, Border: c.Border, Success: c.Success, Warning: c.Warning, Error: c.Error, HeroText: c.HeroText}
	}
	if ty := t.Typography; ty != nil {
		out.Typography = &institutionv1.SiteTypographyTokens{FontFamily: ty.FontFamily, HeadingScale: ty.HeadingScale, BodyScale: ty.BodyScale,
			HeadingWeight: ty.HeadingWeight, LineHeight: ty.LineHeight, LetterSpacing: ty.LetterSpacing, TextAlign: ty.TextAlign}
	}
	if sp := t.Spacing; sp != nil {
		out.Spacing = &institutionv1.SiteSpacingTokens{PaddingScale: sp.PaddingScale, MarginScale: sp.MarginScale, GapScale: sp.GapScale,
			SectionSpacing: sp.SectionSpacing, ContainerWidth: sp.ContainerWidth, ContainerPadding: sp.ContainerPadding}
	}
	if su := t.Surface; su != nil {
		out.Surface = &institutionv1.SiteSurfaceTokens{Shadow: su.Shadow, GridDensity: su.GridDensity, ZIndexStrategy: su.ZIndexStrategy,
			TransitionStyle: su.TransitionStyle, AnimationDuration: su.AnimationDuration}
	}
	return out
}

func fromSiteDesignTokens(t *institutionv1.SiteDesignTokens) *domain.SiteDesignTokens {
	if t == nil {
		return nil
	}
	out := &domain.SiteDesignTokens{}
	if c := t.GetColors(); c != nil {
		out.Colors = &domain.SiteColorTokens{Secondary: c.GetSecondary(), Background: c.GetBackground(), Surface: c.GetSurface(), TextPrimary: c.GetTextPrimary(),
			TextSecondary: c.GetTextSecondary(), Border: c.GetBorder(), Success: c.GetSuccess(), Warning: c.GetWarning(), Error: c.GetError(), HeroText: c.GetHeroText()}
	}
	if ty := t.GetTypography(); ty != nil {
		out.Typography = &domain.SiteTypographyTokens{FontFamily: ty.GetFontFamily(), HeadingScale: ty.GetHeadingScale(), BodyScale: ty.GetBodyScale(),
			HeadingWeight: ty.GetHeadingWeight(), LineHeight: ty.GetLineHeight(), LetterSpacing: ty.GetLetterSpacing(), TextAlign: ty.GetTextAlign()}
	}
	if sp := t.GetSpacing(); sp != nil {
		out.Spacing = &domain.SiteSpacingTokens{PaddingScale: sp.GetPaddingScale(), MarginScale: sp.GetMarginScale(), GapScale: sp.GetGapScale(),
			SectionSpacing: sp.GetSectionSpacing(), ContainerWidth: sp.GetContainerWidth(), ContainerPadding: sp.GetContainerPadding()}
	}
	if su := t.GetSurface(); su != nil {
		out.Surface = &domain.SiteSurfaceTokens{Shadow: su.GetShadow(), GridDensity: su.GetGridDensity(), ZIndexStrategy: su.GetZIndexStrategy(),
			TransitionStyle: su.GetTransitionStyle(), AnimationDuration: su.GetAnimationDuration()}
	}
	return out
}
