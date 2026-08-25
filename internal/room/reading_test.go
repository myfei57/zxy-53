package room

import (
	"testing"

	"dcims/internal/ns"
	"dcims/internal/sensor"
	"dcims/internal/store"
)

// stubReader is a SensorReader that wraps a real OffsetTable + Reader so the
// end-to-end calibration -> display path is exercised through real code.
type stubReader struct {
	tbl    *sensor.OffsetTable
	reader *sensor.Reader
}

func (s *stubReader) ApplyRaw(id string, rawTemp, humidity float64) sensor.Reading {
	return s.reader.ApplyRaw(id, rawTemp, humidity)
}
func (s *stubReader) OffsetFor(id string) (sensor.Offset, bool) {
	return s.tbl.OffsetFor(id)
}
func (s *stubReader) Revision() int { return s.tbl.Revision() }

// TestDisplayTempPicksUpCalibration reproduces the scenario from the field
// report: real temp is 26, platform shows 22 because the stale offset is
// cached and never invalidated after recalibration.
func TestDisplayTempPicksUpCalibration(t *testing.T) {
	st, _ := store.New(t.TempDir())
	tbl, err := sensor.NewOffsetTable(st)
	if err != nil {
		t.Fatalf("NewOffsetTable: %v", err)
	}
	reader := sensor.NewReader(tbl, 8)
	src := &stubReader{tbl: tbl, reader: reader}

	cat, err := NewCatalog(st, ns.NewCatalog())
	if err != nil {
		t.Fatalf("NewCatalog: %v", err)
	}
	if err := cat.Add(Room{ID: "R1", Namespace: "dc-a", SensorID: "S1"}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	// Seed an old offset of -4 (raw 30 -> display 26), then read once so the
	// catalog caches it. This is the stale cache that masked recalibration.
	if _, err := tbl.Calibrate("S1", -4); err != nil {
		t.Fatalf("seed calibrate: %v", err)
	}
	if display, _, err := DisplayTemp(cat, src, "R1", 30, 40); err != nil {
		t.Fatalf("DisplayTemp: %v", err)
	} else if display != 26 {
		t.Fatalf("initial display: want 26, got %v", display)
	}

	// Operator recalibrates to the true offset (raw 22 -> display 26). The
	// catalog must drop its stale cache and reflect the new offset at once.
	if _, err := tbl.Calibrate("S1", 4); err != nil {
		t.Fatalf("recalibrate: %v", err)
	}
	display, _, err := DisplayTemp(cat, src, "R1", 22, 40)
	if err != nil {
		t.Fatalf("DisplayTemp after recal: %v", err)
	}
	if display != 26 {
		t.Fatalf("post-calibration display: want 26, got %v (stale offset not invalidated)", display)
	}
}
