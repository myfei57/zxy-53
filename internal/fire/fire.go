package fire

import (
	"sync"

	"dcims/internal/ac"
	"dcims/internal/store"
)

type Damper struct {
	ID     string
	RoomID string
	Closed bool
}

type Interlock struct {
	Damper  *Damper
	AC      *ac.Cluster
	mu      sync.Mutex
	actions []string
	st      *store.Store
	file    string
}

func NewInterlock(damper *Damper, cluster *ac.Cluster, st *store.Store) (*Interlock, error) {
	interlock := &Interlock{Damper: damper, AC: cluster, st: st, file: "damper-" + damper.ID + ".json"}
	if st.Exists(interlock.file) {
		var saved struct {
			Closed bool
		}
		if err := st.ReadJSON(interlock.file, &saved); err != nil {
			return nil, err
		}
		damper.Closed = saved.Closed
	}
	return interlock, nil
}

func (i *Interlock) Actions() []string {
	i.mu.Lock()
	defer i.mu.Unlock()
	out := make([]string, len(i.actions))
	copy(out, i.actions)
	return out
}
