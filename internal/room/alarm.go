package room

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"dcims/internal/rack"
	"dcims/internal/store"
)

type Alarm struct {
	ID       string
	RoomID   string
	RackID   string
	Kind     string
	Severity string
	Row      string
	Position int
	At       string
	State    string
}

type AlarmLog struct {
	mu     sync.Mutex
	alarms map[string]Alarm
	order  []string
	st     *store.Store
	file   string
}

func NewAlarmLog(st *store.Store) (*AlarmLog, error) {
	l := &AlarmLog{alarms: make(map[string]Alarm), st: st, file: "room-alarms.json"}
	if st.Exists(l.file) {
		var saved struct {
			Alarms []Alarm
		}
		if err := st.ReadJSON(l.file, &saved); err != nil {
			return nil, err
		}
		for _, alarm := range saved.Alarms {
			l.alarms[alarm.ID] = alarm
			l.order = append(l.order, alarm.ID)
		}
	}
	return l, nil
}

func (l *AlarmLog) Raise(m *rack.Mapping, alarm Alarm) (Alarm, error) {
	location, ok := m.HistoryAt(alarm.RackID, 1)
	if !ok {
		return Alarm{}, errors.New("rack not found in mapping")
	}
	alarm.Row = location.Row
	alarm.Position = location.Position
	alarm.ID = uuid.NewString()
	alarm.At = time.Now().UTC().Format(time.RFC3339)
	alarm.State = "open"
	l.mu.Lock()
	l.alarms[alarm.ID] = alarm
	l.order = append(l.order, alarm.ID)
	if err := l.persistLocked(); err != nil {
		l.mu.Unlock()
		return Alarm{}, err
	}
	l.mu.Unlock()
	return alarm, nil
}

func (l *AlarmLog) Confirm(id string) (Alarm, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	alarm, ok := l.alarms[id]
	if !ok {
		return Alarm{}, errors.New("alarm not found")
	}
	alarm.State = "confirmed"
	l.alarms[id] = alarm
	if err := l.persistLocked(); err != nil {
		return Alarm{}, err
	}
	return alarm, nil
}

func (l *AlarmLog) Get(id string) (Alarm, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	alarm, ok := l.alarms[id]
	return alarm, ok
}

func (l *AlarmLog) List() []Alarm {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Alarm, 0, len(l.order))
	for _, id := range l.order {
		out = append(out, l.alarms[id])
	}
	return out
}

func (l *AlarmLog) persistLocked() error {
	out := make([]Alarm, 0, len(l.order))
	for _, id := range l.order {
		out = append(out, l.alarms[id])
	}
	return l.st.WriteJSON(l.file, struct {
		Alarms []Alarm
	}{Alarms: out})
}
