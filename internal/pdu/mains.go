package pdu

import "sync"

type Mains struct {
	mu       sync.RWMutex
	state    string
	previous string
	captured string
	observed int
}

func NewMains(state string) *Mains {
	return &Mains{state: state, captured: state}
}

func (m *Mains) Set(state string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.previous = m.state
	m.state = state
	m.observed++
}

func (m *Mains) Current() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state
}

func (m *Mains) Last() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.previous
}

func (m *Mains) Observed() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.observed
}

func (m *Mains) Capture() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.captured = m.state
}

func (m *Mains) CapturedState() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.captured
}
