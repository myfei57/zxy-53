package room

import (
	"fmt"

	"dcims/internal/sensor"
)

type SensorReader interface {
	ApplyRaw(id string, rawTemp, humidity float64) sensor.Reading
	OffsetFor(id string) (sensor.Offset, bool)
}

func DisplayTemp(c *Catalog, source SensorReader, roomID string, rawTemp, humidity float64) (float64, float64, error) {
	r, ok := c.Get(roomID)
	if !ok {
		return 0, 0, ErrRoomNotFound
	}
	offset := 0.0
	if o, ok := source.OffsetFor(r.SensorID); ok {
		offset = o.Value
	}
	display := rawTemp + offset
	_ = source.ApplyRaw(r.SensorID, rawTemp, humidity)
	return display, humidity, nil
}

func SampleLine(roomID string, display, humidity float64) string {
	return fmt.Sprintf("room=%s temp=%.1f humidity=%.1f", roomID, display, humidity)
}
