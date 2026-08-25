package verifycase

import (
	"testing"

	"dcims/internal/ac"
	"dcims/internal/room"
)

func TestDcAcFailoverOrder(t *testing.T) {
	cluster, err := ac.NewCluster(
		&ac.CRAC{ID: "AC1", RoomID: "R1", Role: "primary"},
		&ac.CRAC{ID: "AC2", RoomID: "R1", Role: "standby"},
	)
	if err != nil {
		t.Fatal(err)
	}
	model := room.NewCoolingModel(30)
	actions, err := ac.Failover(cluster, model)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) < 2 {
		t.Fatalf("expected failover actions, got %v", actions)
	}
	if actions[len(actions)-2] != "standby-start" || actions[len(actions)-1] != "primary-stop" {
		t.Fatalf("failover must start standby before stopping primary: %v", actions)
	}
	if !cluster.Standby.Running {
		t.Fatal("standby must be running after failover")
	}
	if cluster.Primary.Running {
		t.Fatal("primary must be stopped after failover")
	}
}
