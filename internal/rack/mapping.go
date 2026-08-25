package rack

import (
	"errors"
)

type Location struct {
	Row      string
	Position int
	Revision int
}

func (m *Mapping) Move(rackID, row string, position int) (Rack, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.racks[rackID]
	if !ok {
		return Rack{}, errors.New("rack not found")
	}
	current.Row = row
	current.Position = position
	current.MappingRev++
	m.racks[rackID] = current
	m.history[rackID] = append(m.history[rackID], Location{
		Row:      row,
		Position: position,
		Revision: current.MappingRev,
	})
	if err := m.persistLocked(); err != nil {
		current.MappingRev--
		m.racks[rackID] = current
		return Rack{}, err
	}
	return current, nil
}

func (m *Mapping) LocationAt(rackID string) (Location, bool) {
	r, ok := m.Get(rackID)
	if !ok {
		return Location{}, false
	}
	return Location{Row: r.Row, Position: r.Position, Revision: r.MappingRev}, true
}

func (m *Mapping) HistoryAt(rackID string, revision int) (Location, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, location := range m.history[rackID] {
		if location.Revision == revision {
			return location, true
		}
	}
	return Location{}, false
}

func (m *Mapping) LatestLocation(rackID string) (Location, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	entries := m.history[rackID]
	if len(entries) == 0 {
		return Location{}, false
	}
	return entries[len(entries)-1], true
}
