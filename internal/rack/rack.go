package rack

import (
	"errors"
	"sync"

	"dcims/internal/store"
)

type Rack struct {
	ID         string
	Name       string
	RoomID     string
	AssetID    string
	Row        string
	Position   int
	MappingRev int
}

type Mapping struct {
	mu     sync.RWMutex
	racks  map[string]Rack
	order  []string
	history map[string][]Location
	st     *store.Store
	file   string
}

func NewMapping(st *store.Store) (*Mapping, error) {
	m := &Mapping{
		racks:   make(map[string]Rack),
		history: make(map[string][]Location),
		st:      st,
		file:    "racks.json",
	}
	if st.Exists(m.file) {
		var saved struct {
			Racks []Rack
		}
		if err := st.ReadJSON(m.file, &saved); err != nil {
			return nil, err
		}
		for _, r := range saved.Racks {
			m.racks[r.ID] = r
			m.order = append(m.order, r.ID)
			m.history[r.ID] = append(m.history[r.ID], Location{
				Row:      r.Row,
				Position: r.Position,
				Revision: 1,
			})
		}
	}
	return m, nil
}

func (m *Mapping) Register(r Rack) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.ID == "" || r.RoomID == "" {
		return errors.New("rack id and room id are required")
	}
	if _, exists := m.racks[r.ID]; exists {
		return errors.New("rack already registered")
	}
	r.MappingRev = 1
	m.racks[r.ID] = r
	m.order = append(m.order, r.ID)
	m.history[r.ID] = append(m.history[r.ID], Location{
		Row:      r.Row,
		Position: r.Position,
		Revision: 1,
	})
	return m.persistLocked()
}

func (m *Mapping) Get(rackID string) (Rack, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.racks[rackID]
	return r, ok
}

func (m *Mapping) All() []Rack {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Rack, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.racks[id])
	}
	return out
}

func (m *Mapping) ByRoom(roomID string) []Rack {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Rack
	for _, id := range m.order {
		r := m.racks[id]
		if r.RoomID == roomID {
			out = append(out, r)
		}
	}
	return out
}

func (m *Mapping) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.racks)
}

func (m *Mapping) ResolveAsset(assetID string) (Rack, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, id := range m.order {
		r := m.racks[id]
		if r.AssetID == assetID {
			return r, true
		}
	}
	return Rack{}, false
}

func (m *Mapping) persistLocked() error {
	out := make([]Rack, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.racks[id])
	}
	return m.st.WriteJSON(m.file, struct {
		Racks []Rack
	}{Racks: out})
}
