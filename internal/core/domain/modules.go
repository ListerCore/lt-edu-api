package domain

// OptionalModule is a module an institution may turn off without touching code (RF01). The core modules (structure,
// enrollment, attendance, grades…) are always on; these are the ones served by a gRPC service no other module uses,
// so the API can refuse that service whole. Live classes, virtual tutoring and permanence are not here: their
// services also serve tutoring, psychology and the classroom
type OptionalModule struct {
	Key  string
	Name string
	// Kinds are the institution kinds whose services answer this module; nil means every kind. It mirrors the
	// guard of each service, so Configuración never offers a switch that changes nothing
	Kinds []string
}

// OptionalModules in the order Configuración lists them; the keys are the panel's module keys
var OptionalModules = []OptionalModule{
	{Key: "payments", Name: "Pensiones y pagos"},
	{Key: "classroom", Name: "Aula virtual"},
	// ExamsService refuses every kind but the pre-university academy (ErrNotAnAcademy)
	{Key: "mock-exams", Name: "Simulacros, ranking y banco de preguntas", Kinds: []string{KindCEPRE}},
	{Key: "compliance", Name: "Cumplimiento DRE"},
	// The association exists in Educación Básica only (Ley N.° 28628); ApafaService refuses the rest
	{Key: "apafa", Name: "APAFA", Kinds: []string{KindEBR, KindEBA, KindEBE}},
}

// AppliesTo tells whether the module exists for an institution of that kind
func (m OptionalModule) AppliesTo(kind string) bool {
	if m.Kinds == nil {
		return true
	}
	for _, k := range m.Kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// OptionalModulesFor lists the optional modules of an institution kind, in the order Configuración shows them
func OptionalModulesFor(kind string) []OptionalModule {
	out := make([]OptionalModule, 0, len(OptionalModules))
	for _, m := range OptionalModules {
		if m.AppliesTo(kind) {
			out = append(out, m)
		}
	}
	return out
}

// IsOptionalModule tells whether key names one of OptionalModules
func IsOptionalModule(key string) bool {
	for _, m := range OptionalModules {
		if m.Key == key {
			return true
		}
	}
	return false
}

// ModuleState is an optional module and whether the institution has it on
type ModuleState struct {
	OptionalModule
	Enabled bool
}

var (
	ErrModuleDisabled = newError(KindForbidden, "module_disabled", "Este módulo está desactivado en tu institución.")
	ErrModuleUnknown  = newError(KindInvalid, "module_unknown", "Ese módulo no se puede activar ni desactivar.")
	// The module exists, but not for the kind of the institution (mock exams outside a CEPRE, APAFA outside EB)
	ErrModuleNotApplicable = newError(KindInvalid, "module_not_applicable", "Ese módulo no está disponible para el tipo de tu institución.")
	ErrModulesReadOnly     = newError(KindForbidden, "modules_read_only", "Solo dirección activa o desactiva los módulos.")
)
