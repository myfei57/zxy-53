package sensor

import (
	"errors"
	"sync"

	"dcims/internal/store"
)

type Sensor struct {
	ID     string
	RoomID string
	Kind   string
	Unit   string
}

type Registry struct {
	mu      sync.RWMutex
	sensors map[string]Sensor
	order   []string
	st      *store.Store
	file    string
}

func NewRegistry(st *store.Store) (*Registry, error) {
	r := &Registry{sensors: make(map[string]Sensor), st: st, file: "sensors.json"}
	if st.Exists(r.file) {
		var saved struct {
			Sensors []Sensor
		}
		if err := st.ReadJSON(r.file, &saved); err != nil {
			return nil, err
		}
		for _, s := range saved.Sensors {
			r.sensors[s.ID] = s
			r.order = append(r.order, s.ID)
		}
	}
	return r, nil
}

func (r *Registry) Add(s Sensor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s.ID == "" || s.RoomID == "" {
		return errors.New("sensor id and room id are required")
	}
	if _, exists := r.sensors[s.ID]; exists {
		return errors.New("sensor already registered")
	}
	r.sensors[s.ID] = s
	r.order = append(r.order, s.ID)
	return r.persistLocked()
}

func (r *Registry) Get(id string) (Sensor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sensors[id]
	return s, ok
}

func (r *Registry) Sensors() []Sensor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Sensor, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.sensors[id])
	}
	return out
}

func (r *Registry) persistLocked() error {
	out := make([]Sensor, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.sensors[id])
	}
	return r.st.WriteJSON(r.file, struct {
		Sensors []Sensor
	}{Sensors: out})
}
