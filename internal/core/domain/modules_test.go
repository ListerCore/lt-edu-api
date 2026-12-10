package domain

import (
	"slices"
	"testing"
)

// The matrix Configuración offers: which optional module exists in each institution kind
func TestOptionalModulesPerKind(t *testing.T) {
	want := map[string][]string{
		KindEBR:       {"payments", "classroom", "compliance", "apafa"},
		KindEBA:       {"payments", "classroom", "compliance", "apafa"},
		KindEBE:       {"payments", "classroom", "compliance", "apafa"},
		KindCEPRE:     {"payments", "classroom", "mock-exams", "compliance"},
		KindInstitute: {"payments", "classroom", "compliance"},
	}
	for kind, keys := range want {
		got := []string{}
		for _, m := range OptionalModulesFor(kind) {
			got = append(got, m.Key)
		}
		// Same keys and the same order as OptionalModules, so Configuración keeps its layout
		if !slices.Equal(got, keys) {
			t.Errorf("%s: got %v, want %v", kind, got, keys)
		}
	}
}

// Every optional module applies to some kind, and an unknown kind only keeps the unrestricted ones
func TestOptionalModuleAppliesTo(t *testing.T) {
	for _, m := range OptionalModules {
		applies := false
		for _, k := range []string{KindEBR, KindEBA, KindEBE, KindCEPRE, KindInstitute} {
			applies = applies || m.AppliesTo(k)
		}
		if !applies {
			t.Errorf("%s applies to no institution kind", m.Key)
		}
		if m.AppliesTo("unknown") != (m.Kinds == nil) {
			t.Errorf("%s: an unknown kind gets only the modules without restriction", m.Key)
		}
	}
	for _, kind := range []string{KindEBR, KindEBA, KindEBE, KindCEPRE, KindInstitute} {
		if len(OptionalModulesFor(kind)) == 0 {
			t.Errorf("%s has no optional module left", kind)
		}
	}
}
