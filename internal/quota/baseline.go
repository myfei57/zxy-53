package quota

import (
	"errors"
	"sync"
	"time"

	"dcims/internal/store"
)

type Baseline struct {
	RoomID      string
	InstalledKW float64
	BaselineKW  float64
	UpdatedAt   string
}

type Store struct {
	mu       sync.Mutex
	data     map[string]Baseline
	ceilings map[string]float64
	st       *store.Store
	file     string
}

func NewStore(st *store.Store) (*Store, error) {
	s := &Store{
		data:     make(map[string]Baseline),
		ceilings: make(map[string]float64),
		st:       st,
		file:     "baselines.json",
	}
	if st.Exists(s.file) {
		var saved struct {
			Baselines []Baseline
		}
		if err := st.ReadJSON(s.file, &saved); err != nil {
			return nil, err
		}
		for _, b := range saved.Baselines {
			s.data[b.RoomID] = b
		}
	}
	return s, nil
}

func (s *Store) SetCeiling(roomID string, kw float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ceilings[roomID] = kw
}

func (s *Store) Set(b Baseline) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.RoomID == "" {
		return errors.New("room id is required")
	}
	b.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.data[b.RoomID] = b
	return s.persistLocked()
}

func (s *Store) Get(roomID string) (Baseline, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.data[roomID]
	return b, ok
}

func (s *Store) All() []Baseline {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Baseline, 0, len(s.data))
	for _, b := range s.data {
		out = append(out, b)
	}
	return out
}

func (s *Store) UpdateBaseline(roomID string, installed, baseline float64) (Baseline, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.data[roomID]
	if !ok {
		return Baseline{}, errors.New("baseline not found")
	}
	current.InstalledKW = installed
	current.BaselineKW = baseline
	current.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.data[roomID] = current
	if err := s.persistLocked(); err != nil {
		return Baseline{}, err
	}
	return current, nil
}

func (s *Store) Refresh(roomID string, installed float64) (Baseline, error) {
	s.mu.Lock()
	current, ok := s.data[roomID]
	if !ok {
		s.mu.Unlock()
		return Baseline{}, errors.New("baseline not found")
	}
	if ceiling, exists := s.ceilings[roomID]; exists && installed > ceiling {
		s.mu.Unlock()
		return Baseline{}, errors.New("installed power exceeds room ceiling")
	}
	s.mu.Unlock()
	if current.InstalledKW == installed && current.BaselineKW == installed {
		return current, nil
	}
	return s.UpdateBaseline(roomID, installed, installed)
}

func (s *Store) persistLocked() error {
	out := make([]Baseline, 0, len(s.data))
	for _, b := range s.data {
		out = append(out, b)
	}
	return s.st.WriteJSON(s.file, struct {
		Baselines []Baseline
	}{Baselines: out})
}
