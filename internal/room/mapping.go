package room

type ZoneRouter interface {
	Route(probeID string) (string, int, error)
}

func RouteLeak(c *Catalog, router ZoneRouter, probeID string) (string, int, error) {
	zone, rev, err := router.Route(probeID)
	if err != nil {
		return "", 0, err
	}
	c.mu.Lock()
	c.zones[probeID] = zone
	c.mu.Unlock()
	return zone, rev, nil
}

func (c *Catalog) CachedZones() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]string, len(c.zones))
	for id, zone := range c.zones {
		out[id] = zone
	}
	return out
}
