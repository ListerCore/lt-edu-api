package service

import (
	"testing"

	"api/internal/core/domain"
)

func TestNormalizePopupMissingStaysMissing(t *testing.T) {
	d := &domain.SiteDesign{}
	fields := map[string]string{}
	normalizeDesign(d, fields)
	if len(fields) != 0 {
		t.Fatalf("expected no errors, got %v", fields)
	}
	if d.Popup != nil {
		t.Fatalf("a site saved before the pop-up style must keep it nil, got %+v", d.Popup)
	}
}

func TestNormalizePopupEmptyValuesTakeDefaults(t *testing.T) {
	d := &domain.SiteDesign{Popup: &domain.SitePopupStyle{BorderRadius: 16}}
	fields := map[string]string{}
	normalizePopup(d, fields)
	if len(fields) != 0 {
		t.Fatalf("expected no errors, got %v", fields)
	}
	p := d.Popup
	if p.Variant != "auto" || p.BorderWidth != "thin" || p.BorderStyle != "solid" || p.BackdropMode != "blur_dim" {
		t.Fatalf("unexpected defaults: %+v", p)
	}
}

func TestNormalizePopupAcceptsEveryCatalogValue(t *testing.T) {
	for _, v := range domain.SitePopupVariants {
		for _, m := range domain.SitePopupBackdropModes {
			d := &domain.SiteDesign{Popup: &domain.SitePopupStyle{Variant: v, BackdropMode: m, BorderWidth: "thick", BorderStyle: "double", BorderColor: "#AABBCC", BackdropTintColor: "#0f172a"}}
			fields := map[string]string{}
			normalizePopup(d, fields)
			if len(fields) != 0 {
				t.Fatalf("variant %q mode %q: unexpected errors %v", v, m, fields)
			}
			if d.Popup.BorderColor != "#aabbcc" {
				t.Fatalf("colors are stored lowercase, got %q", d.Popup.BorderColor)
			}
		}
	}
}

func TestNormalizePopupRejectsUnknownOptions(t *testing.T) {
	cases := []domain.SitePopupStyle{
		{Variant: "banner"},
		{BorderWidth: "huge"},
		{BorderStyle: "dotted"},
		{BackdropMode: "glass"},
		{BorderColor: "red"},
		{BackdropTintColor: "#12345"},
	}
	for _, c := range cases {
		c := c
		d := &domain.SiteDesign{Popup: &c}
		fields := map[string]string{}
		normalizePopup(d, fields)
		if fields["design.popup"] == "" {
			t.Fatalf("expected design.popup error for %+v", c)
		}
	}
}

func TestNormalizePopupClampsNumbers(t *testing.T) {
	d := &domain.SiteDesign{Popup: &domain.SitePopupStyle{BorderRadius: 99, BackdropBlurAmount: -3, BackdropOpacity: 150}}
	fields := map[string]string{}
	normalizePopup(d, fields)
	if len(fields) != 0 {
		t.Fatalf("out of range numbers are clamped, not rejected: %v", fields)
	}
	p := d.Popup
	if p.BorderRadius != domain.MaxSitePopupRadius || p.BackdropBlurAmount != 0 || p.BackdropOpacity != domain.MaxSitePopupOpacity {
		t.Fatalf("unexpected clamp: %+v", p)
	}
}
