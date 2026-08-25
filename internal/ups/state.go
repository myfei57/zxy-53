package ups

import "dcims/internal/pdu"

func Decide(m MainsProvider) string {
	if m.CapturedState() == "fluctuation" {
		return "bypass"
	}
	return "inverter"
}

func Transition(u *Unit, target string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.path = target
	u.bypassOn = target == "bypass"
	u.inverterOn = target == "inverter"
	u.history = append(u.history, target)
}

func TransferConcurrent(u *Unit, m MainsProvider, sw *pdu.Switch) error {
	target := Decide(m)
	Transition(u, target)
	if sw != nil {
		sw.SetPath(u.ID, target)
	}
	return nil
}
