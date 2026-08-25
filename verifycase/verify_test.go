package verifycase

import (
	"testing"

	"dcims/internal/ac"
	"dcims/internal/fire"
	"dcims/internal/store"
)

func TestDcFireInterlockOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cluster, err := ac.NewCluster(
		&ac.CRAC{ID: "AC1", RoomID: "R1", Role: "primary"},
		&ac.CRAC{ID: "AC2", RoomID: "R1", Role: "standby"},
	)
	if err != nil {
		t.Fatal(err)
	}
	interlock, err := fire.NewInterlock(&fire.Damper{ID: "D1", RoomID: "R1"}, cluster, st)
	if err != nil {
		t.Fatal(err)
	}
	actions := interlock.OnSmoke()
	if len(actions) == 0 {
		t.Fatal("no interlock actions recorded")
	}
	if actions[0] != "damper-closed" {
		t.Fatalf("damper must close before CRAC stops: %v", actions)
	}
	if !interlock.Damper.Closed {
		t.Fatal("damper must be closed after smoke")
	}
	if cluster.Running() != 0 {
		t.Fatal("all CRAC units must be stopped after smoke")
	}
}
