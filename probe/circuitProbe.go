package probe

import "time"

type CircuitProbe struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e CircuitProbe) Clone() CircuitProbe {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *CircuitProbe) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
