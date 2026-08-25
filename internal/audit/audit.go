package audit

import (
	"sync"
	"time"

	"github.com/google/uuid"

	"dcims/internal/store"
)

type Entry struct {
	ID     string
	Seq    int
	At     string
	Action string
	Target string
	Detail string
}

type Log struct {
	mu      sync.Mutex
	seq     int
	entries []Entry
	st      *store.Store
	file    string
}

func NewLog(st *store.Store) (*Log, error) {
	log := &Log{st: st, file: "audit.json"}
	if st.Exists(log.file) {
		var saved struct {
			Seq     int
			Entries []Entry
		}
		if err := st.ReadJSON(log.file, &saved); err != nil {
			return nil, err
		}
		log.seq = saved.Seq
		log.entries = saved.Entries
	}
	return log, nil
}

func (l *Log) Record(action, target, detail string) (Entry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seq++
	entry := Entry{
		ID:     uuid.NewString(),
		Seq:    l.seq,
		At:     time.Now().UTC().Format(time.RFC3339),
		Action: action,
		Target: target,
		Detail: detail,
	}
	l.entries = append(l.entries, entry)
	if err := l.persistLocked(); err != nil {
		l.seq--
		l.entries = l.entries[:len(l.entries)-1]
		return Entry{}, err
	}
	return entry, nil
}

func (l *Log) persistLocked() error {
	saved := struct {
		Seq     int
		Entries []Entry
	}{Seq: l.seq, Entries: l.entries}
	return l.st.WriteJSON(l.file, saved)
}

func (l *Log) Recent(n int) []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n <= 0 || n > len(l.entries) {
		n = len(l.entries)
	}
	out := make([]Entry, n)
	copy(out, l.entries[len(l.entries)-n:])
	return out
}

func (l *Log) ByAction(action string) []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []Entry
	for _, entry := range l.entries {
		if entry.Action == action {
			out = append(out, entry)
		}
	}
	return out
}

func (l *Log) Count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func (l *Log) Last() (Entry, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) == 0 {
		return Entry{}, false
	}
	return l.entries[len(l.entries)-1], true
}
