package leak

import (
	"errors"
	"sync"

	"dcims/internal/store"
)

type Probe struct {
	ID     string
	Name   string
	Zone   string
	Active bool
}

type ProbeRegistry struct {
	mu    sync.RWMutex
	items map[string]Probe
	order []string
	st    *store.Store
	file  string
}

func NewProbeRegistry(st *store.Store) (*ProbeRegistry, error) {
	r := &ProbeRegistry{items: make(map[string]Probe), st: st, file: "probes.json"}
	if st.Exists(r.file) {
		var saved struct {
			Probes []Probe
		}
		if err := st.ReadJSON(r.file, &saved); err != nil {
			return nil, err
		}
		for _, probe := range saved.Probes {
			r.items[probe.ID] = probe
			r.order = append(r.order, probe.ID)
		}
	}
	return r, nil
}

func (r *ProbeRegistry) Register(probe Probe) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if probe.ID == "" {
		return errors.New("probe id is required")
	}
	if _, exists := r.items[probe.ID]; exists {
		return errors.New("probe already registered")
	}
	probe.Active = true
	r.items[probe.ID] = probe
	r.order = append(r.order, probe.ID)
	return r.persistLocked()
}

func (r *ProbeRegistry) Get(id string) (Probe, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	probe, ok := r.items[id]
	return probe, ok
}

func (r *ProbeRegistry) List() []Probe {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Probe, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out
}

func (r *ProbeRegistry) persistLocked() error {
	out := make([]Probe, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return r.st.WriteJSON(r.file, struct {
		Probes []Probe
	}{Probes: out})
}
