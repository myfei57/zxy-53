package ac

import "strconv"

func Summary(c *Cluster) map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return map[string]string{
		"primary_id":    c.Primary.ID,
		"primary_run":   strconv.FormatBool(c.Primary.Running),
		"standby_id":    c.Standby.ID,
		"standby_run":   strconv.FormatBool(c.Standby.Running),
		"running_count": strconv.Itoa(c.runningLocked()),
		"actions":       strconv.Itoa(len(c.actions)),
	}
}
