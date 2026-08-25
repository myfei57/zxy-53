package verifycase

import (
	"testing"

	"dcims/internal/pdu"
	"dcims/internal/rack"
)

func TestDcPduPowerOffOrder(t *testing.T) {
	pduUnit := pdu.NewPDU("P1", "R1", "PDU-A", []string{"B1", "B2", "B3"})
	r := rack.Rack{ID: "RK1", RoomID: "R1"}
	ops, err := rack.PowerOff(pduUnit, r, []string{"B1", "B2"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"close-branch:B1", "close-branch:B2", "close-main"}
	if len(ops) != len(want) {
		t.Fatalf("unexpected operation count: %d", len(ops))
	}
	for i := range want {
		if ops[i] != want[i] {
			t.Fatalf("op %d = %s, want %s", i, ops[i], want[i])
		}
	}
	if !pduUnit.MainClosed() {
		t.Fatal("main breaker must be closed after power off")
	}
	for _, branch := range pduUnit.Branches() {
		if branch.ID == "B1" || branch.ID == "B2" {
			if !branch.Closed {
				t.Fatalf("branch %s must be closed", branch.ID)
			}
		}
	}
}
