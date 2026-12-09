// Minimal internal/godebug shim for upstream Go 1.27.5 stdlib packages.
package godebug

type Setting struct {
	name string
}

func New(name string) *Setting {
	return &Setting{name: name}
}

func (s *Setting) Name() string   { return s.name }
func (s *Setting) Value() string  { return "" }
func (s *Setting) IncNonDefault() {}
