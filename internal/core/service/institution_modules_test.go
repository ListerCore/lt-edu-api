package service

import (
	"testing"

	"api/internal/core/domain"
)

var institutionKinds = []string{domain.KindEBR, domain.KindEBA, domain.KindEBE, domain.KindCEPRE, domain.KindInstitute}

// optionalModule finds a module of domain.OptionalModules by key
func optionalModule(t *testing.T, key string) domain.OptionalModule {
	t.Helper()
	for _, m := range domain.OptionalModules {
		if m.Key == key {
			return m
		}
	}
	t.Fatalf("optional module %q missing", key)
	return domain.OptionalModule{}
}

// The kinds of each module must be the ones its service answers: otherwise Configuración shows a switch that does
// nothing (the bug of M14 C1) or hides one that still matters
func TestOptionalModuleKindsMatchTheServices(t *testing.T) {
	exams, apafa := optionalModule(t, "mock-exams"), optionalModule(t, "apafa")
	for _, kind := range institutionKinds {
		// exams_service.go: scope refuses every kind but KindCEPRE
		if exams.AppliesTo(kind) != (kind == domain.KindCEPRE) {
			t.Errorf("mock-exams in %s: module and ExamsService disagree", kind)
		}
		if apafa.AppliesTo(kind) != apafaInstitutionKinds[kind] {
			t.Errorf("apafa in %s: module and ApafaService disagree", kind)
		}
	}
	// A CEBA never sees the CEPRE module (M07): question bank, mock exams and rankings stay locked
	if exams.AppliesTo(domain.KindEBA) {
		t.Fatal("mock exams must not be offered to a CEBA")
	}
}
