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
	rev     int
	st      *store.Store
	file    string
}

func NewOffsetTable(st *store.Store) (*OffsetTable, error) {
	t := &OffsetTable{offsets: make(map[string]Offset), st: st, file: "offsets.json"}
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

// Calibrate applies the offset for id to the live table immediately so that
// subsequent reads (OffsetFor) and temperature conversion pick it up at once.
// The previous value is restored on persistence failure.
func (t *OffsetTable) Calibrate(id string, value float64) (Offset, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rev++
	prev, hadPrev := t.offsets[id]
	offset := Offset{Value: value, AppliedAt: time.Now().UTC().Format(time.RFC3339), Revision: t.rev}
	t.offsets[id] = offset
	if err := t.persistLocked(); err != nil {
		if hadPrev {
			t.offsets[id] = prev
		} else {
			delete(t.offsets, id)
		}
		t.rev--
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

func (t *OffsetTable) persistLocked() error {
	return t.st.WriteJSON(t.file, struct {
		Revision int
		Offsets  map[string]Offset
	}{Revision: t.rev, Offsets: t.offsets})
}
