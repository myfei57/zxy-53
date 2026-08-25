package ups

import "sync"

type Unit struct {
	ID         string
	Name       string
	mu         sync.Mutex
	path       string
	bypassOn   bool
	inverterOn bool
	history    []string
}

func NewUnit(id, name string) *Unit {
	u := &Unit{ID: id, Name: name, path: "inverter", inverterOn: true}
	u.history = append(u.history, "inverter")
	return u
}

func CurrentPath(u *Unit) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.path
}

func Outputs(u *Unit) (bypass, inverter bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.bypassOn, u.inverterOn
}

func History(u *Unit) []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := make([]string, len(u.history))
	copy(out, u.history)
	return out
}
