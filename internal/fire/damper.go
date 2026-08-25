package fire

func (i *Interlock) CloseDamper() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Damper.Closed = true
	i.actions = append(i.actions, "damper-closed")
	return i.st.WriteJSON(i.file, struct {
		Closed bool
	}{Closed: true})
}

func (i *Interlock) OpenDamper() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Damper.Closed = false
	i.actions = append(i.actions, "damper-open")
	return i.st.WriteJSON(i.file, struct {
		Closed bool
	}{Closed: false})
}
