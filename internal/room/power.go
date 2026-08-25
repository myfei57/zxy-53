package room

import "dcims/internal/quota"

func Expand(c *Catalog, q *quota.Store, roomID string, addKW float64) (Room, error) {
	r, ok := c.Get(roomID)
	if !ok {
		return Room{}, ErrRoomNotFound
	}
	baseline, err := quota.ExpandCapacity(q, roomID, addKW)
	if err != nil {
		return Room{}, err
	}
	r.InstalledKW = baseline.InstalledKW
	r.BaselineKW = baseline.BaselineKW
	if err := c.Update(r); err != nil {
		return Room{}, err
	}
	return r, nil
}
