package leak

import (
	"errors"
	"sync"

	"dcims/internal/store"
)

type ZoneMapping struct {
	mu      sync.RWMutex
	entries map[string]string
	rev     int
	st      *store.Store
	file    string
}

func NewZoneMapping(st *store.Store) (*ZoneMapping, error) {
	z := &ZoneMapping{entries: make(map[string]string), st: st, file: "leak-zones.json"}
	if st.Exists(z.file) {
		var saved struct {
			Revision int
			Entries  map[string]string
		}
		if err := st.ReadJSON(z.file, &saved); err != nil {
			return nil, err
		}
		z.rev = saved.Revision
		z.entries = saved.Entries
	}
	return z, nil
}

func (z *ZoneMapping) Set(probeID, zone string) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.rev++
	z.entries[probeID] = zone
	return z.persistLocked()
}

func (z *ZoneMapping) Route(probeID string) (string, int, error) {
	z.mu.RLock()
	defer z.mu.RUnlock()
	zone, ok := z.entries[probeID]
	if !ok {
		return "", z.rev, errors.New("probe has no zone mapping")
	}
	return zone, z.rev, nil
}

func (z *ZoneMapping) Version() int {
	z.mu.RLock()
	defer z.mu.RUnlock()
	return z.rev
}

func (z *ZoneMapping) All() map[string]string {
	z.mu.RLock()
	defer z.mu.RUnlock()
	out := make(map[string]string, len(z.entries))
	for id, zone := range z.entries {
		out[id] = zone
	}
	return out
}

func (z *ZoneMapping) persistLocked() error {
	return z.st.WriteJSON(z.file, struct {
		Revision int
		Entries  map[string]string
	}{Revision: z.rev, Entries: z.entries})
}
