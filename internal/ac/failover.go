package ac

type TempModel interface {
	TempAt(running int) float64
	AlarmAt(temp float64) bool
}

func Failover(c *Cluster, model TempModel) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Primary.Running = false
	c.Primary.LastAction = "stop"
	c.actions = append(c.actions, "primary-stop")
	c.Standby.Running = true
	c.Standby.LastAction = "start"
	c.actions = append(c.actions, "standby-start")
	return c.actions, nil
}
