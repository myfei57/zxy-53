package room

import "dcims/internal/quota"

func Expand(c *Catalog, q *quota.Store, roomID string, addKW float64) (Room, error) {
	r, ok := c.Get(roomID)
	if !ok {
		return Room{}, ErrRoomNotFound
	}
	r.InstalledKW += addKW
	_ = c.Update(r)
	return r, nil
}
