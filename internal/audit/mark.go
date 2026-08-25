package audit

import (
	"sync"

	"dcims/internal/store"
)

type Mark struct {
	mu        sync.Mutex
	confirmed map[string]bool
	st        *store.Store
	file      string
}

func NewMark(st *store.Store) (*Mark, error) {
	mark := &Mark{confirmed: make(map[string]bool), st: st, file: "marks.json"}
	if st.Exists(mark.file) {
		var saved map[string]bool
		if err := st.ReadJSON(mark.file, &saved); err != nil {
			return nil, err
		}
		mark.confirmed = saved
	}
	return mark, nil
}

func (m *Mark) Confirm(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.confirmed[id] {
		return false
	}
	m.confirmed[id] = true
	_ = m.st.WriteJSON(m.file, m.confirmed)
	return true
}

func (m *Mark) IsConfirmed(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.confirmed[id]
}

func (m *Mark) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.confirmed)
}

func (m *Mark) IDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.confirmed))
	for id := range m.confirmed {
		ids = append(ids, id)
	}
	return ids
}
