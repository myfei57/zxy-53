package verifycase

import (
	"sync"
	"testing"

	"dcims/internal/pdu"
	"dcims/internal/ups"
)

func TestDcConcurrentUpsTransfer(t *testing.T) {
	mains := pdu.NewMains("normal")
	unit := ups.NewUnit("U6", "UPS-6")
	sw := pdu.NewSwitch()
	const workers = 16
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ups.TransferConcurrent(unit, mains, sw); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	bypass, inverter := ups.Outputs(unit)
	if bypass == inverter {
		t.Fatalf("outputs must settle on exactly one path: bypass=%v inverter=%v", bypass, inverter)
	}
	if path := ups.CurrentPath(unit); path != "inverter" {
		t.Fatalf("path = %s, want inverter", path)
	}
}
