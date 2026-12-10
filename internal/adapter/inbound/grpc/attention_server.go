package grpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog"

	"api/internal/adapter/inbound/grpc/gen/attentionv1"
	"api/internal/core/domain"
	"api/internal/core/service"
)

// attentionServer exposes service.AttentionService (contact inbox and Libro de Reclamaciones) to lt-edu-app's server
type attentionServer struct {
	attentionv1.UnimplementedAttentionServiceServer
	attention *service.AttentionService
	logger    zerolog.Logger
}

func (s *attentionServer) fail(method string, err error) error {
	var de *domain.Error
	if !errors.As(err, &de) {
		s.logger.Error().Err(err).Str("method", method).Msg("attention grpc call failed")
	}
	return fromDomain(err)
}

func attentionInstant(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func attentionInstantPtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return attentionInstant(*t)
}

func toContactRequest(r domain.ContactRequest) *attentionv1.ContactRequest {
	return &attentionv1.ContactRequest{Id: r.ID, FullName: r.FullName, Relation: r.Relation, Email: r.Email, Phone: r.Phone, Topic: r.Topic,
		Interest: r.Interest, Message: r.Message, ConsentAt: attentionInstant(r.ConsentAt), ConsentRecordedAt: attentionInstant(r.ConsentRecordedAt),
		Status: r.Status, StatusNote: r.StatusNote, HandledByName: r.HandledByName, HandledAt: attentionInstantPtr(r.HandledAt), MailStatus: r.MailStatus,
		CreatedAt: attentionInstant(r.CreatedAt)}
}

func toComplaint(c domain.Complaint, daysLeft int) *attentionv1.Complaint {
	amount := ""
	if c.AmountCents != nil {
		amount = fmt.Sprintf("%d.%02d", *c.AmountCents/100, *c.AmountCents%100)
	}
	return &attentionv1.Complaint{Id: c.ID, Code: c.Code, Year: int32(c.Year), Number: int32(c.Number), ProviderName: c.ProviderName,
		ProviderAddress: c.ProviderAddress, FullName: c.FullName, DocumentType: c.DocumentType, DocumentNumber: c.DocumentNumber, Address: c.Address,
		Phone: c.Phone, Email: c.Email, GuardianName: c.GuardianName, ServiceDescription: c.ServiceDescription, Amount: amount, Kind: c.Kind,
		Detail: c.Detail, Request: c.Request, AcceptedAt: attentionInstant(c.AcceptedAt), FiledAt: attentionInstant(c.FiledAt), DueOn: formatDate(c.DueOn),
		Status: c.Status, Response: c.Response, AnsweredAt: attentionInstantPtr(c.AnsweredAt), AnsweredByName: c.AnsweredByName, MailStatus: c.MailStatus,
		ResponseMailStatus: c.ResponseMailStatus, BusinessDaysLeft: int32(daysLeft)}
}

func (s *attentionServer) GetAttentionSummary(ctx context.Context, req *attentionv1.GetAttentionSummaryRequest) (*attentionv1.GetAttentionSummaryResponse, error) {
	sum, err := s.attention.Summary(ctx, bearer(ctx), req.GetInstitutionSlug())
	if err != nil {
		return nil, s.fail("GetAttentionSummary", err)
	}
	return &attentionv1.GetAttentionSummaryResponse{NewContactRequests: int32(sum.NewContactRequests), PendingComplaints: int32(sum.PendingComplaints),
		DueSoonComplaints: int32(sum.DueSoonComplaints), OverdueComplaints: int32(sum.OverdueComplaints)}, nil
}

// cursor parses the (before_at, before_id) pair of a paged list
func cursor(at, id string) (*time.Time, error) {
	if at == "" && id == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil || id == "" {
		return nil, domain.Validation(map[string]string{"beforeAt": "Cursor no válido."})
	}
	return &t, nil
}

func (s *attentionServer) ListContactRequests(ctx context.Context, req *attentionv1.ListContactRequestsRequest) (*attentionv1.ListContactRequestsResponse, error) {
	f := domain.ContactFilter{Status: req.GetStatus(), Topic: req.GetTopic(), BeforeID: req.GetBeforeId(), Limit: int(req.GetLimit())}
	from, err := optionalDate("from", req.GetFrom())
	if err != nil {
		return nil, s.fail("ListContactRequests", err)
	}
	to, err := optionalDate("to", req.GetTo())
	if err != nil {
		return nil, s.fail("ListContactRequests", err)
	}
	// Days are Lima days; "to" is included
	if from != nil {
		t := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, domain.Lima)
		f.From = &t
	}
	if to != nil {
		t := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, domain.Lima).AddDate(0, 0, 1)
		f.To = &t
	}
	if f.BeforeAt, err = cursor(req.GetBeforeAt(), req.GetBeforeId()); err != nil {
		return nil, s.fail("ListContactRequests", err)
	}
	page, err := s.attention.ListContactRequests(ctx, bearer(ctx), req.GetInstitutionSlug(), f)
	if err != nil {
		return nil, s.fail("ListContactRequests", err)
	}
	out := &attentionv1.ListContactRequestsResponse{HasMore: page.HasMore, NextBeforeId: page.NextID, Requests: []*attentionv1.ContactRequest{}}
	if page.NextAt != nil {
		out.NextBeforeAt = page.NextAt.UTC().Format(time.RFC3339Nano)
	}
	for _, r := range page.Requests {
		out.Requests = append(out.Requests, toContactRequest(r))
	}
	return out, nil
}

func (s *attentionServer) GetContactRequest(ctx context.Context, req *attentionv1.GetContactRequestRequest) (*attentionv1.GetContactRequestResponse, error) {
	r, err := s.attention.GetContactRequest(ctx, bearer(ctx), req.GetInstitutionSlug(), req.GetId())
	if err != nil {
		return nil, s.fail("GetContactRequest", err)
	}
	return &attentionv1.GetContactRequestResponse{Request: toContactRequest(r)}, nil
}

func (s *attentionServer) SetContactRequestStatus(ctx context.Context, req *attentionv1.SetContactRequestStatusRequest) (*attentionv1.SetContactRequestStatusResponse, error) {
	r, err := s.attention.SetContactRequestStatus(ctx, bearer(ctx), req.GetInstitutionSlug(), req.GetId(), req.GetStatus(), req.GetNote())
	if err != nil {
		return nil, s.fail("SetContactRequestStatus", err)
	}
	return &attentionv1.SetContactRequestStatusResponse{Request: toContactRequest(r)}, nil
}

func (s *attentionServer) ListComplaints(ctx context.Context, req *attentionv1.ListComplaintsRequest) (*attentionv1.ListComplaintsResponse, error) {
	f := domain.ComplaintFilter{Year: int(req.GetYear()), Status: req.GetStatus(), Due: req.GetDue(), BeforeID: req.GetBeforeId(), Limit: int(req.GetLimit())}
	var err error
	if f.BeforeAt, err = cursor(req.GetBeforeAt(), req.GetBeforeId()); err != nil {
		return nil, s.fail("ListComplaints", err)
	}
	page, err := s.attention.ListComplaints(ctx, bearer(ctx), req.GetInstitutionSlug(), f)
	if err != nil {
		return nil, s.fail("ListComplaints", err)
	}
	out := &attentionv1.ListComplaintsResponse{HasMore: page.HasMore, NextBeforeId: page.NextID, Complaints: []*attentionv1.Complaint{}}
	if page.NextAt != nil {
		out.NextBeforeAt = page.NextAt.UTC().Format(time.RFC3339Nano)
	}
	for _, c := range page.Complaints {
		out.Complaints = append(out.Complaints, toComplaint(c, page.DaysLeft[c.ID]))
	}
	return out, nil
}

func (s *attentionServer) GetComplaint(ctx context.Context, req *attentionv1.GetComplaintRequest) (*attentionv1.GetComplaintResponse, error) {
	d, err := s.attention.GetComplaint(ctx, bearer(ctx), req.GetInstitutionSlug(), req.GetId())
	if err != nil {
		return nil, s.fail("GetComplaint", err)
	}
	return &attentionv1.GetComplaintResponse{Complaint: toComplaint(d.Complaint, d.DaysLeft)}, nil
}

func (s *attentionServer) AnswerComplaint(ctx context.Context, req *attentionv1.AnswerComplaintRequest) (*attentionv1.AnswerComplaintResponse, error) {
	d, err := s.attention.AnswerComplaint(ctx, bearer(ctx), req.GetInstitutionSlug(), req.GetId(), req.GetResponse())
	if err != nil {
		return nil, s.fail("AnswerComplaint", err)
	}
	return &attentionv1.AnswerComplaintResponse{Complaint: toComplaint(d.Complaint, d.DaysLeft)}, nil
}

func (s *attentionServer) ResendComplaintMail(ctx context.Context, req *attentionv1.ResendComplaintMailRequest) (*attentionv1.ResendComplaintMailResponse, error) {
	d, err := s.attention.ResendComplaintMail(ctx, bearer(ctx), req.GetInstitutionSlug(), req.GetId())
	if err != nil {
		return nil, s.fail("ResendComplaintMail", err)
	}
	return &attentionv1.ResendComplaintMailResponse{Complaint: toComplaint(d.Complaint, d.DaysLeft)}, nil
}

func (s *attentionServer) ExportComplaints(ctx context.Context, req *attentionv1.ExportComplaintsRequest) (*attentionv1.ExportComplaintsResponse, error) {
	name, content, err := s.attention.ExportComplaints(ctx, bearer(ctx), req.GetInstitutionSlug(), int(req.GetYear()))
	if err != nil {
		return nil, s.fail("ExportComplaints", err)
	}
	return &attentionv1.ExportComplaintsResponse{FileName: name, Content: content}, nil
}
