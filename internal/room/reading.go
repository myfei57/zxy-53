package room

import (
	"fmt"

	"dcims/internal/sensor"
)

type SensorReader interface {
	ApplyRaw(id string, rawTemp, humidity float64) sensor.Reading
	OffsetFor(id string) (sensor.Offset, bool)
	Revision() int
}

func DisplayTemp(c *Catalog, source SensorReader, roomID string, rawTemp, humidity float64) (float64, float64, error) {
	r, ok := c.Get(roomID)
	if !ok {
		return 0, 0, ErrRoomNotFound
	}
	c.mu.Lock()
	// Drop the cached offsets when the offset table revision moved on, so a
	// freshly calibrated offset is picked up on the very next conversion.
	if c.offsets == nil || c.offsetRev != source.Revision() {
		c.offsets = make(map[string]float64)
		c.offsetRev = source.Revision()
	}
	offset, ok := c.offsets[r.SensorID]
	if !ok {
		if o, found := source.OffsetFor(r.SensorID); found {
			offset = o.Value
		}
		c.offsets[r.SensorID] = offset
	}
	c.mu.Unlock()
	display := rawTemp + offset
	_ = source.ApplyRaw(r.SensorID, rawTemp, humidity)
	return display, humidity, nil
}

func SampleLine(roomID string, display, humidity float64) string {
	return fmt.Sprintf("room=%s temp=%.1f humidity=%.1f", roomID, display, humidity)
}
