package ac

import "errors"

type TempModel interface {
	TempAt(running int) float64
	AlarmAt(temp float64) bool
}

func Failover(c *Cluster, model TempModel) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Standby.Running = true
	c.Standby.LastAction = "start"
	c.actions = append(c.actions, "standby-start")
	if model != nil && model.AlarmAt(model.TempAt(1)) {
		c.Standby.Running = false
		c.Standby.LastAction = "stop"
		c.actions = append(c.actions, "standby-stop")
		return c.actions, errors.New("standby cannot hold cooling")
	}
	c.Primary.Running = false
	c.Primary.LastAction = "stop"
	c.actions = append(c.actions, "primary-stop")
	return c.actions, nil
}
