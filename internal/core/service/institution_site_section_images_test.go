package service

import (
	"context"
	"io"
	"testing"

	"api/internal/core/domain"
)

type memStore struct{ deleted []string }

func (m *memStore) Ready() bool { return true }
func (m *memStore) Put(context.Context, string, string, io.Reader, int64) error {
	return nil
}
func (m *memStore) Get(context.Context, string) (io.ReadCloser, int64, error) { return nil, 0, nil }
func (m *memStore) Delete(_ context.Context, key string) error {
	m.deleted = append(m.deleted, key)
	return nil
}

const uploaded = "0123456789abcdef0123456789abcdef.webp"

// A block or card image is an https address or the name of an uploaded file; any other name is refused
func TestSectionImageAcceptsUploadedNames(t *testing.T) {
	for v, ok := range map[string]bool{
		uploaded:                               true,
		"https://cdn.example.com/a":            true,
		"0123456789abcdef.webp":                false,
		"../secret.webp":                       false,
		uploaded + ".exe":                      false,
		"0123456789ABCDEF0123456789abcdef.png": false,
	} {
		if _, got := cleanSectionImage(v); got != ok {
			t.Errorf("cleanSectionImage(%q) = %v, want %v", v, got, ok)
		}
	}
}

// A save removes only the uploaded images the sections no longer use; https addresses are never touched
func TestDropUnusedSiteMedia(t *testing.T) {
	other := "fedcba9876543210fedcba9876543210.jpg"
	before := &domain.SiteSections{
		Benefits: domain.SiteSection{ImageURL: uploaded, Items: []domain.SiteSectionItem{{ImageURL: other}, {ImageURL: "https://cdn.example.com/x.png"}}},
	}
	after := &domain.SiteSections{Benefits: domain.SiteSection{ImageURL: uploaded}}
	store := &memStore{}
	s := &InstitutionService{store: store}
	s.dropUnusedSiteMedia(context.Background(), "inst-1", before, after)
	if len(store.deleted) != 1 || store.deleted[0] != "sites/inst-1/media/"+other {
		t.Fatalf("deleted = %v", store.deleted)
	}
	store.deleted = nil
	s.dropUnusedSiteMedia(context.Background(), "inst-1", before, nil)
	if len(store.deleted) != 0 {
		t.Fatalf("a save without sections must not delete: %v", store.deleted)
	}
}
