package ups

import "dcims/internal/pdu"

type MainsProvider interface {
	Current() string
	Last() string
	CapturedState() string
}

// Transfer moves a UPS onto the path dictated by the mains provider.
//
// The whole operation — deciding the target, committing the Unit's output
// state, and publishing the new path on the transfer switch — runs under the
// Unit's mutex. Two transfers targeting the same UPS therefore serialize: the
// second waits for the first to finish instead of interleaving field writes.
// That interleaving is what left a UPS momentarily driving both bypass and
// inverter at once when both mains feeds fluctuated in the same second. Each
// UPS owns its own mutex, so independent UPSs never block each other.
func Transfer(u *Unit, m MainsProvider, sw *pdu.Switch) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	target := Decide(m)
	Transition(u, target)
	if sw != nil {
		sw.SetPath(u.ID, target)
	}
	return nil
}
