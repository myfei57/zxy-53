package verifycase

import (
	"testing"

	"dcims/internal/ns"
	"dcims/internal/quota"
	"dcims/internal/room"
	"dcims/internal/store"
)

func TestDcPowerBaselineFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	quotas, err := quota.NewStore(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := quotas.Set(quota.Baseline{RoomID: "R1", InstalledKW: 100, BaselineKW: 100}); err != nil {
		t.Fatal(err)
	}
	quotas.SetCeiling("R1", 150)
	catalog, err := room.NewCatalog(st, ns.NewCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.Add(room.Room{ID: "R1", Namespace: "dc-a", InstalledKW: 100, BaselineKW: 100, SensorID: "S1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := room.Expand(catalog, quotas, "R1", 100); err == nil {
		t.Fatal("expansion beyond the power ceiling must be rejected")
	}
	baseline, ok := quotas.Get("R1")
	if !ok {
		t.Fatal("baseline missing")
	}
	if baseline.InstalledKW != 100 || baseline.BaselineKW != 100 {
		t.Fatalf("baseline must stay unchanged after rejected expansion: %+v", baseline)
	}
}
