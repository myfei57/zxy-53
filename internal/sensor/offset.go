package sensor

import (
	"sync"
	"time"

	"dcims/internal/store"
)

type Offset struct {
	Value     float64
	AppliedAt string
	Revision  int
}

type OffsetTable struct {
	mu      sync.Mutex
	offsets map[string]Offset
	pending map[string]Offset
	rev     int
	st      *store.Store
	file    string
}

func NewOffsetTable(st *store.Store) (*OffsetTable, error) {
	t := &OffsetTable{offsets: make(map[string]Offset), pending: make(map[string]Offset), st: st, file: "offsets.json"}
	if st.Exists(t.file) {
		var saved struct {
			Revision int
			Offsets  map[string]Offset
		}
		if err := st.ReadJSON(t.file, &saved); err != nil {
			return nil, err
		}
		t.rev = saved.Revision
		t.offsets = saved.Offsets
	}
	return t, nil
}

func (t *OffsetTable) Calibrate(id string, value float64) (Offset, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rev++
	offset := Offset{Value: value, AppliedAt: time.Now().UTC().Format(time.RFC3339), Revision: t.rev}
	t.pending[id] = offset
	if err := t.st.WriteJSON("offsets-pending.json", struct {
		Revision int
		Offsets  map[string]Offset
	}{Revision: t.rev, Offsets: t.pending}); err != nil {
		t.rev--
		delete(t.pending, id)
		return Offset{}, err
	}
	return offset, nil
}

func (t *OffsetTable) OffsetFor(id string) (Offset, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	o, ok := t.offsets[id]
	return o, ok
}

func (t *OffsetTable) Revision() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.rev
}

func (t *OffsetTable) All() map[string]Offset {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make(map[string]Offset, len(t.offsets))
	for id, offset := range t.offsets {
		out[id] = offset
	}
	return out
}
