package ac

import (
	"errors"
	"sync"
)

type CRAC struct {
	ID         string
	RoomID     string
	Role       string
	Running    bool
	LastAction string
}

type Cluster struct {
	Primary *CRAC
	Standby *CRAC
	mu      sync.Mutex
	actions []string
}

func NewCluster(primary, standby *CRAC) (*Cluster, error) {
	if primary == nil || standby == nil {
		return nil, errors.New("primary and standby are required")
	}
	primary.Running = true
	primary.LastAction = "start"
	standby.Running = false
	cluster := &Cluster{Primary: primary, Standby: standby}
	cluster.actions = append(cluster.actions, "primary-start")
	return cluster, nil
}

func (c *Cluster) Running() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.runningLocked()
}

func (c *Cluster) runningLocked() int {
	count := 0
	if c.Primary.Running {
		count++
	}
	if c.Standby.Running {
		count++
	}
	return count
}

func (c *Cluster) Actions() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.actions))
	copy(out, c.actions)
	return out
}

func (c *Cluster) Units() []CRAC {
	c.mu.Lock()
	defer c.mu.Unlock()
	return []CRAC{*c.Primary, *c.Standby}
}
