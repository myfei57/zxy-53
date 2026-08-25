package room

import (
	"errors"
	"sync"

	"dcims/internal/ns"
	"dcims/internal/store"
)

type Room struct {
	ID            string
	Name          string
	Namespace     string
	Zone          string
	CoolingTarget float64
	InstalledKW   float64
	BaselineKW    float64
	SensorID      string
	Temp          float64
	Humidity      float64
}

var ErrRoomNotFound = errors.New("room not found")

type Catalog struct {
	mu         sync.RWMutex
	rooms      map[string]Room
	order      []string
	zones      map[string]string
	st         *store.Store
	file       string
	namespaces *ns.Catalog
}

func NewCatalog(st *store.Store, namespaces *ns.Catalog) (*Catalog, error) {
	c := &Catalog{
		rooms:      make(map[string]Room),
		zones:      make(map[string]string),
		st:         st,
		file:       "rooms.json",
		namespaces: namespaces,
	}
	if st.Exists(c.file) {
		var saved struct {
			Rooms []Room
		}
		if err := st.ReadJSON(c.file, &saved); err != nil {
			return nil, err
		}
		for _, r := range saved.Rooms {
			c.rooms[r.ID] = r
			c.order = append(c.order, r.ID)
			c.namespaces.AddRoom(r.Namespace, r.ID)
		}
	}
	return c, nil
}

func (c *Catalog) Add(r Room) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if r.ID == "" || r.Namespace == "" {
		return errors.New("room id and namespace are required")
	}
	if _, exists := c.rooms[r.ID]; exists {
		return errors.New("room already registered")
	}
	c.rooms[r.ID] = r
	c.order = append(c.order, r.ID)
	c.namespaces.AddRoom(r.Namespace, r.ID)
	return c.persistLocked()
}

func (c *Catalog) Get(id string) (Room, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	r, ok := c.rooms[id]
	return r, ok
}

func (c *Catalog) Update(r Room) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.rooms[r.ID]; !ok {
		return ErrRoomNotFound
	}
	c.rooms[r.ID] = r
	return c.persistLocked()
}

func (c *Catalog) Remove(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.rooms[id]
	if !ok {
		return ErrRoomNotFound
	}
	delete(c.rooms, id)
	for i, item := range c.order {
		if item == id {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}
	c.namespaces.RemoveRoom(r.Namespace, id)
	if err := c.persistLocked(); err != nil {
		return err
	}
	if len(c.order) == 0 {
		_ = c.st.Remove(c.file)
	}
	return nil
}

func (c *Catalog) List() []Room {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Room, 0, len(c.order))
	for _, id := range c.order {
		out = append(out, c.rooms[id])
	}
	return out
}

func (c *Catalog) SetTemp(id string, temp, humidity float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.rooms[id]
	if !ok {
		return ErrRoomNotFound
	}
	r.Temp = temp
	r.Humidity = humidity
	c.rooms[id] = r
	return c.persistLocked()
}

func (c *Catalog) persistLocked() error {
	out := make([]Room, 0, len(c.order))
	for _, id := range c.order {
		out = append(out, c.rooms[id])
	}
	return c.st.WriteJSON(c.file, struct {
		Rooms []Room
	}{Rooms: out})
}
