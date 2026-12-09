package grpc

import (
	"reflect"
	"testing"

	"google.golang.org/protobuf/proto"

	"api/internal/adapter/inbound/grpc/gen/institutionv1"
	"api/internal/core/domain"
)

// design.sectionStyles and the section images survive the wire both ways (domain → proto → bytes → proto → domain)
func TestSectionStylesRoundTrip(t *testing.T) {
	in := domain.InstitutionSite{
		Design: &domain.SiteDesign{Style: "modern", SectionStyles: map[string]domain.SiteSectionStyle{
			"benefits": {Align: "center", TitleSize: "xl", Background: "custom", BackgroundColor: "#0f172a", Mobile: &domain.SiteSectionResponsive{Columns: "1", Media: "hide"}},
		}},
		Sections: &domain.SiteSections{Benefits: domain.SiteSection{Enabled: true, Title: "B", ImageURL: "https://cdn.example.com/s.png", Items: []domain.SiteSectionItem{{Key: "star", Title: "T", ImageURL: "https://cdn.example.com/a.png"}}}},
	}
	raw, err := proto.Marshal(toSite(in))
	if err != nil {
		t.Fatal(err)
	}
	var wire institutionv1.Site
	if err := proto.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	out := fromSite(&wire)
	if !reflect.DeepEqual(out.Design.SectionStyles, in.Design.SectionStyles) {
		t.Errorf("sectionStyles = %+v, want %+v", out.Design.SectionStyles, in.Design.SectionStyles)
	}
	if out.Sections.Benefits.ImageURL != in.Sections.Benefits.ImageURL || out.Sections.Benefits.Items[0].ImageURL != "https://cdn.example.com/a.png" {
		t.Errorf("images lost: %+v", out.Sections.Benefits)
	}
	if fromSectionStyles(nil) != nil || toSectionStyles(nil) != nil {
		t.Error("an absent map should stay absent")
	}
}
