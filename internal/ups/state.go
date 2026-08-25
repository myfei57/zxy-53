package ups

import "dcims/internal/pdu"

func Decide(m MainsProvider) string {
	if m.CapturedState() == "fluctuation" {
		return "bypass"
	}
	return "inverter"
}

// Transition commits the Unit's output state to target.
//
// It must be called with u.mu already held: both call sites (Transfer and
// TransferConcurrent) take the lock around the whole decide→commit→publish
// sequence, and sync.Mutex is not reentrant, so Transition cannot take it
// itself. Holding the lock across all three steps — not just the field writes
// — is what guarantees the published switch path matches the committed output
// state, and that a second concurrent transfer can't observe a half-applied
// state where bypass and inverter are both momentarily true.
func Transition(u *Unit, target string) {
	u.path = target
	u.bypassOn = target == "bypass"
	u.inverterOn = target == "inverter"
	u.history = append(u.history, target)
}

// TransferConcurrent is the concurrent-safe entry point for transfers kicked
// off in parallel (e.g. both mains feeds fluctuating within the same second).
//
// Like Transfer it serializes per-UPS by holding u.mu across the entire
// decide→commit→publish sequence, so N concurrent transfers on the same UPS
// apply one at a time in a defined order rather than interleaving field
// writes. Each UPS owns its own mutex, so transfers against different UPSs run
// independently. The remaining work after the switch — recording the transfer
// in the audit log — happens back in the caller, outside the lock, so logging
// never blocks another UPS's transfer.
func TransferConcurrent(u *Unit, m MainsProvider, sw *pdu.Switch) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	target := Decide(m)
	Transition(u, target)
	if sw != nil {
		sw.SetPath(u.ID, target)
	}
	return nil
}
