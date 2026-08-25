package verifycase

import (
	"testing"

	"dcims/internal/rack"
	"dcims/internal/room"
	"dcims/internal/store"
)

func TestDcRackMappingFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mapping, err := rack.NewMapping(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := mapping.Register(rack.Rack{ID: "RK1", Name: "A-01", RoomID: "R1", AssetID: "AST-001", Row: "A", Position: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := mapping.Move("RK1", "B", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := mapping.Move("RK1", "C", 3); err != nil {
		t.Fatal(err)
	}
	alarms, err := room.NewAlarmLog(st)
	if err != nil {
		t.Fatal(err)
	}
	alarm, err := alarms.Raise(mapping, room.Alarm{RoomID: "R1", RackID: "RK1", Kind: "temp", Severity: "high"})
	if err != nil {
		t.Fatal(err)
	}
	if alarm.Row != "C" {
		t.Fatalf("alarm routed to row %s, want C", alarm.Row)
	}
	if alarm.Position != 3 {
		t.Fatalf("alarm routed to position %d, want 3", alarm.Position)
	}
}
