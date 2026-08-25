package verifycase

import (
	"testing"

	"dcims/internal/audit"
	"dcims/internal/leak"
	"dcims/internal/store"
)

func TestDcConcurrentLeakConfirm(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	board, err := leak.NewAlarmBoard(st)
	if err != nil {
		t.Fatal(err)
	}
	mark, err := audit.NewMark(st)
	if err != nil {
		t.Fatal(err)
	}
	first, err := board.Raise("LP1", "east")
	if err != nil {
		t.Fatal(err)
	}
	second, err := board.Raise("LP2", "west")
	if err != nil {
		t.Fatal(err)
	}
	results := leak.ConfirmMany(board, mark, []string{first.ID, second.ID})
	for _, id := range []string{first.ID, second.ID} {
		if !results[id] {
			t.Fatalf("alarm %s was not confirmed", id)
		}
		alarm, ok := board.Get(id)
		if !ok || alarm.State != "confirmed" {
			t.Fatalf("alarm %s state = %v", id, alarm.State)
		}
		if !mark.IsConfirmed(id) {
			t.Fatalf("mark %s missing", id)
		}
	}
}
