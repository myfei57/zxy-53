package leak

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"dcims/internal/store"
)

type Alarm struct {
	ID      string
	ProbeID string
	Zone    string
	At      string
	State   string
}

type AlarmBoard struct {
	mu     sync.Mutex
	alarms map[string]Alarm
	order  []string
	st     *store.Store
	file   string
}

func NewAlarmBoard(st *store.Store) (*AlarmBoard, error) {
	b := &AlarmBoard{alarms: make(map[string]Alarm), st: st, file: "leak-alarms.json"}
	if st.Exists(b.file) {
		var saved struct {
			Alarms []Alarm
		}
		if err := st.ReadJSON(b.file, &saved); err != nil {
			return nil, err
		}
		for _, alarm := range saved.Alarms {
			b.alarms[alarm.ID] = alarm
			b.order = append(b.order, alarm.ID)
		}
	}
	return b, nil
}

func (b *AlarmBoard) Raise(probeID, zone string) (Alarm, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	alarm := Alarm{
		ID:      uuid.NewString(),
		ProbeID: probeID,
		Zone:    zone,
		At:      time.Now().UTC().Format(time.RFC3339),
		State:   "open",
	}
	b.alarms[alarm.ID] = alarm
	b.order = append(b.order, alarm.ID)
	if err := b.persistLocked(); err != nil {
		delete(b.alarms, alarm.ID)
		return Alarm{}, err
	}
	return alarm, nil
}

func (b *AlarmBoard) Confirm(id string) (Alarm, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	alarm, ok := b.alarms[id]
	if !ok {
		return Alarm{}, errors.New("alarm not found")
	}
	alarm.State = "confirmed"
	b.alarms[id] = alarm
	if err := b.persistLocked(); err != nil {
		return Alarm{}, err
	}
	return alarm, nil
}

func (b *AlarmBoard) Get(id string) (Alarm, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	alarm, ok := b.alarms[id]
	return alarm, ok
}

func (b *AlarmBoard) List() []Alarm {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Alarm, 0, len(b.order))
	for _, id := range b.order {
		out = append(out, b.alarms[id])
	}
	return out
}

func (b *AlarmBoard) Unconfirmed() []Alarm {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Alarm
	for _, id := range b.order {
		alarm := b.alarms[id]
		if alarm.State != "confirmed" {
			out = append(out, alarm)
		}
	}
	return out
}

func (b *AlarmBoard) persistLocked() error {
	out := make([]Alarm, 0, len(b.order))
	for _, id := range b.order {
		out = append(out, b.alarms[id])
	}
	return b.st.WriteJSON(b.file, struct {
		Alarms []Alarm
	}{Alarms: out})
}
