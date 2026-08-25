package ac

func StopAll(c *Cluster) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Primary.Running {
		c.Primary.Running = false
		c.Primary.LastAction = "stop"
		c.actions = append(c.actions, "crac-stop")
	}
	if c.Standby.Running {
		c.Standby.Running = false
		c.Standby.LastAction = "stop"
		c.actions = append(c.actions, "crac-stop")
	}
	return c.actions
}

func StartPrimary(c *Cluster) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.Primary.Running {
		c.Primary.Running = true
		c.Primary.LastAction = "start"
		c.actions = append(c.actions, "primary-start")
	}
	return c.actions
}
