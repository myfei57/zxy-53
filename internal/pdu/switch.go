package pdu

import "sync"

type Switch struct {
	mu   sync.Mutex
	path map[string]string
}

func NewSwitch() *Switch {
	return &Switch{path: make(map[string]string)}
}

func (s *Switch) SetPath(unitID, path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.path[unitID] = path
}

func (s *Switch) Path(unitID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, ok := s.path[unitID]
	return path, ok
}

func (s *Switch) AllPaths() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]string, len(s.path))
	for id, path := range s.path {
		out[id] = path
	}
	return out
}

func (s *Switch) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.path)
}
