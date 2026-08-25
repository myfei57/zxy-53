package ns

import "sync"

type Catalog struct {
	mu    sync.RWMutex
	rooms map[string]map[string]bool
}

func NewCatalog() *Catalog {
	return &Catalog{
		rooms: make(map[string]map[string]bool),
	}
}

func (c *Catalog) AddRoom(namespace, roomID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rooms[namespace] == nil {
		c.rooms[namespace] = make(map[string]bool)
	}
	c.rooms[namespace][roomID] = true
}

func (c *Catalog) RoomCount(namespace string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.rooms[namespace])
}

func (c *Catalog) RemoveRoom(namespace, roomID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rooms[namespace] != nil {
		delete(c.rooms[namespace], roomID)
	}
}

func (c *Catalog) HasRoom(namespace, roomID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rooms[namespace][roomID]
}
