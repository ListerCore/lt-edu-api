package grpc

import (
	"testing"

	"api/internal/core/domain"
)

// Every optional module has the gRPC service the interceptor refuses, and every guarded service names one
func TestEveryOptionalModuleHasItsService(t *testing.T) {
	guarded := map[string]bool{}
	for _, key := range moduleOfService {
		guarded[key] = true
		if !domain.IsOptionalModule(key) {
			t.Errorf("service guarded by %q, which is not an optional module", key)
		}
	}
	for _, m := range domain.OptionalModules {
		if !guarded[m.Key] {
			t.Errorf("optional module %q has no guarded service", m.Key)
		}
	}
}
