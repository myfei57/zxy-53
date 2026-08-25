package ac

type TempModel interface {
	TempAt(running int) float64
	AlarmAt(temp float64) bool
}

func Failover(c *Cluster, model TempModel) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// 先启备机带载、再停主机，保证主备切换期间始终有制冷输出，
	// 避免出现无制冷空窗导致温度冲过告警阈值（>30°C）。
	c.Standby.Running = true
	c.Standby.LastAction = "start"
	c.actions = append(c.actions, "standby-start")
	c.Primary.Running = false
	c.Primary.LastAction = "stop"
	c.actions = append(c.actions, "primary-stop")
	return c.actions, nil
}
