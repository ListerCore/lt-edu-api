package domain

// SiteSectionStyle is how one home block looks (Configuración › Sitio web › Secciones › Editor visual, set by the
// platform). Every field is optional: empty follows the site style, so it is left out of the stored JSON
type SiteSectionStyle struct {
	Align               string                 `json:"align,omitempty"`
	Width               string                 `json:"width,omitempty"`
	Padding             string                 `json:"padding,omitempty"`
	Gap                 string                 `json:"gap,omitempty"`
	MediaMode           string                 `json:"mediaMode,omitempty"`
	MediaPosition       string                 `json:"mediaPosition,omitempty"`
	IconStyle           string                 `json:"iconStyle,omitempty"`
	IconShape           string                 `json:"iconShape,omitempty"`
	IconSize            string                 `json:"iconSize,omitempty"`
	ImageAspect         string                 `json:"imageAspect,omitempty"`
	ImageFit            string                 `json:"imageFit,omitempty"`
	ImageRadius         string                 `json:"imageRadius,omitempty"`
	TitleSize           string                 `json:"titleSize,omitempty"`
	TitleWeight         string                 `json:"titleWeight,omitempty"`
	SubtitleSize        string                 `json:"subtitleSize,omitempty"`
	BodySize            string                 `json:"bodySize,omitempty"`
	Background          string                 `json:"background,omitempty"`
	BackgroundColor     string                 `json:"backgroundColor,omitempty"`
	CardBackground      string                 `json:"cardBackground,omitempty"`
	CardBackgroundColor string                 `json:"cardBackgroundColor,omitempty"`
	TextColor           string                 `json:"textColor,omitempty"`
	MutedColor          string                 `json:"mutedColor,omitempty"`
	AccentColor         string                 `json:"accentColor,omitempty"`
	CardRadius          string                 `json:"cardRadius,omitempty"`
	Border              string                 `json:"border,omitempty"`
	Shadow              string                 `json:"shadow,omitempty"`
	Desktop             *SiteSectionResponsive `json:"desktop,omitempty"`
	Tablet              *SiteSectionResponsive `json:"tablet,omitempty"`
	Mobile              *SiteSectionResponsive `json:"mobile,omitempty"`
}

// SiteSectionResponsive overrides a block for one screen size; empty follows the block's own layout
type SiteSectionResponsive struct {
	Columns string `json:"columns,omitempty"`
	Align   string `json:"align,omitempty"`
	Media   string `json:"media,omitempty"`
	Padding string `json:"padding,omitempty"`
}

// SiteSectionStyleKeys are the blocks that take a visual style (the cover has its own editor)
var SiteSectionStyleKeys = []string{"platform", "benefits", "modalities", "structure", "enrollment", "faq", "cta"}

// SiteSectionStyleOptions are the closed values of each choice; "" (or "inherit") always means "follow the style"
var SiteSectionStyleOptions = map[string][]string{
	"align":          {"left", "center", "right"},
	"width":          {"narrow", "default", "wide", "full"},
	"spacing":        {"compact", "normal", "relaxed"},
	"mediaMode":      {"icon", "image", "both", "none", "hover_reveal", "hover_caption", "image_only"},
	"mediaPosition":  {"top", "left", "right", "background", "cover_card", "section_bg", "section_split"},
	"iconStyle":      {"solid", "soft", "outline", "gradient", "none"},
	"iconShape":      {"square", "rounded", "circle"},
	"size3":          {"sm", "md", "lg"},
	"imageAspect":    {"auto", "16:9", "4:3", "1:1"},
	"imageFit":       {"cover", "contain"},
	"radius":         {"none", "sm", "md", "lg", "full"},
	"titleSize":      {"sm", "md", "lg", "xl"},
	"titleWeight":    {"medium", "semibold", "bold", "extrabold"},
	"background":     {"surface", "alt", "brand", "gradient", "custom"},
	"cardBackground": {"surface", "transparent", "brand_soft", "custom"},
	"border":         {"none", "thin", "strong", "accent"},
	"shadow":         {"none", "sm", "md", "lg", "glow"},
	"media":          {"show", "hide"},
	"padding2":       {"compact", "normal"},
}

// SiteSectionMaxColumns caps the grid columns of each screen size
var SiteSectionMaxColumns = map[string]int{"desktop": 4, "tablet": 3, "mobile": 2}
