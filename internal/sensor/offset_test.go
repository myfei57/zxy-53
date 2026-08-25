package sensor

import (
	"testing"

	"dcims/internal/store"
)

// TestCalibrateTakesEffectImmediately reproduces the bug where a freshly
// calibrated offset sat in a pending map and was never visible to OffsetFor,
// so the display temperature never changed.
func TestCalibrateTakesEffectImmediately(t *testing.T) {
	st, _ := store.New(t.TempDir())
	tbl, err := NewOffsetTable(st)
	if err != nil {
		t.Fatalf("NewOffsetTable: %v", err)
	}

	// Baseline: no offset registered.
	if o, ok := tbl.OffsetFor("S1"); ok {
		t.Fatalf("expected no offset before calibrate, got %v", o)
	}

	// Calibrate with +4 (raw 22 -> display 26).
	if _, err := tbl.Calibrate("S1", 4); err != nil {
		t.Fatalf("Calibrate: %v", err)
	}

	o, ok := tbl.OffsetFor("S1")
	if !ok {
		t.Fatal("expected offset to be live after calibrate")
	}
	if o.Value != 4 {
		t.Fatalf("expected offset value 4, got %v", o.Value)
	}

	// Recalibrate to a different value and confirm it replaces the old one
	// immediately (no pending/commit step).
	if _, err := tbl.Calibrate("S1", -2); err != nil {
		t.Fatalf("recalibrate: %v", err)
	}
	o, _ = tbl.OffsetFor("S1")
	if o.Value != -2 {
		t.Fatalf("expected recalibrated value -2, got %v", o.Value)
	}

	// The live offsets file must hold the current value, not a pending one.
	t2, err := NewOffsetTable(st)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	o, ok = t2.OffsetFor("S1")
	if !ok || o.Value != -2 {
		t.Fatalf("expected -2 to survive reload, got %v ok=%v", o.Value, ok)
	}
}
