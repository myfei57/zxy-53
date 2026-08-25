package fire

import "dcims/internal/ac"

func (i *Interlock) OnSmoke() []string {
	_ = i.CloseDamper()
	i.mu.Lock()
	_ = ac.StopAll(i.AC)
	i.actions = append(i.actions, "crac-stop")
	i.mu.Unlock()
	return i.Actions()
}

func (i *Interlock) Reset() []string {
	_ = i.OpenDamper()
	_ = ac.StartPrimary(i.AC)
	return i.Actions()
}
