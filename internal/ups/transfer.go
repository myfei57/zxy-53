package ups

import "dcims/internal/pdu"

type MainsProvider interface {
	Current() string
	Last() string
	CapturedState() string
}

func Transfer(u *Unit, m MainsProvider, sw *pdu.Switch) error {
	target := Decide(m)
	Transition(u, target)
	if sw != nil {
		sw.SetPath(u.ID, target)
	}
	return nil
}
