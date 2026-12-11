package grpc

import (
	"context"
	"time"

	"api/internal/adapter/inbound/grpc/gen/institutionv1"
	"api/internal/core/domain"
)

// toSiteTemplate maps a stored template to the wire; the site goes through toSite like any saved site
func toSiteTemplate(t domain.SiteTemplate) *institutionv1.SiteTemplate {
	out := &institutionv1.SiteTemplate{Id: t.ID, Name: t.Name, Description: t.Description, Site: toSite(t.Site), UpdatedByName: t.UpdatedByName}
	if !t.UpdatedAt.IsZero() {
		out.UpdatedAt = t.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return out
}

// ListSiteTemplates: the platform's own site templates (superadmin only)
func (s *institutionServer) ListSiteTemplates(ctx context.Context, req *institutionv1.ListSiteTemplatesRequest) (*institutionv1.ListSiteTemplatesResponse, error) {
	list, err := s.institution.SiteTemplates(ctx, bearer(ctx), req.GetInstitutionSlug())
	if err != nil {
		return nil, s.fail("ListSiteTemplates", err)
	}
	out := &institutionv1.ListSiteTemplatesResponse{Templates: make([]*institutionv1.SiteTemplate, 0, len(list))}
	for _, t := range list {
		out.Templates = append(out.Templates, toSiteTemplate(t))
	}
	return out, nil
}

// SaveSiteTemplate creates or rewrites a template from the site being edited
func (s *institutionServer) SaveSiteTemplate(ctx context.Context, req *institutionv1.SaveSiteTemplateRequest) (*institutionv1.SaveSiteTemplateResponse, error) {
	t := req.GetTemplate()
	saved, err := s.institution.SaveSiteTemplate(ctx, bearer(ctx), req.GetInstitutionSlug(),
		domain.SiteTemplate{ID: t.GetId(), Name: t.GetName(), Description: t.GetDescription(), Site: fromSite(t.GetSite())})
	if err != nil {
		return nil, s.fail("SaveSiteTemplate", err)
	}
	return &institutionv1.SaveSiteTemplateResponse{Template: toSiteTemplate(saved)}, nil
}

// DeleteSiteTemplate removes a template
func (s *institutionServer) DeleteSiteTemplate(ctx context.Context, req *institutionv1.DeleteSiteTemplateRequest) (*institutionv1.DeleteSiteTemplateResponse, error) {
	if err := s.institution.DeleteSiteTemplate(ctx, bearer(ctx), req.GetInstitutionSlug(), req.GetId()); err != nil {
		return nil, s.fail("DeleteSiteTemplate", err)
	}
	return &institutionv1.DeleteSiteTemplateResponse{}, nil
}
