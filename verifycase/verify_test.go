package verifycase

import (
	"testing"

	"dcims/internal/ns"
	"dcims/internal/room"
	"dcims/internal/sensor"
	"dcims/internal/store"
)

func TestDcSensorCalibrationFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initial := map[string]sensor.Offset{
		"S1": {Value: -4, AppliedAt: "seed", Revision: 1},
	}
	if err := st.WriteJSON("offsets.json", struct {
		Revision int
		Offsets  map[string]sensor.Offset
	}{Revision: 1, Offsets: initial}); err != nil {
		t.Fatal(err)
	}
	offsets, err := sensor.NewOffsetTable(st)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := sensor.NewRegistry(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.Add(sensor.Sensor{ID: "S1", RoomID: "R1", Kind: "temp-humidity", Unit: "celsius"}); err != nil {
		t.Fatal(err)
	}
	catalog, err := room.NewCatalog(st, ns.NewCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.Add(room.Room{ID: "R1", Namespace: "dc-a", SensorID: "S1"}); err != nil {
		t.Fatal(err)
	}
	reader := sensor.NewReader(offsets, 16)
	display, _, err := room.DisplayTemp(catalog, reader, "R1", 26, 50)
	if err != nil {
		t.Fatal(err)
	}
	if display != 22 {
		t.Fatalf("initial display = %v, want 22", display)
	}
	if _, err := offsets.Calibrate("S1", 0); err != nil {
		t.Fatal(err)
	}
	display, _, err = room.DisplayTemp(catalog, reader, "R1", 26, 50)
	if err != nil {
		t.Fatal(err)
	}
	if display != 26 {
		t.Fatalf("display after calibration = %v, want 26", display)
	}
	fresh, err := sensor.NewOffsetTable(st)
	if err != nil {
		t.Fatal(err)
	}
	freshOffset, ok := fresh.OffsetFor("S1")
	if !ok || freshOffset.Value != 0 {
		t.Fatalf("reloaded offset = %+v, want 0 after calibration", freshOffset)
	}
}
