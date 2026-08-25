package sensor

import "sync"

type Reading struct {
	SensorID    string
	RawTemp     float64
	DisplayTemp float64
	Humidity    float64
	OffsetUsed  float64
}

type Reader struct {
	mu       sync.Mutex
	offsets  *OffsetTable
	recent   []Reading
	capacity int
}

func NewReader(offsets *OffsetTable, capacity int) *Reader {
	if capacity <= 0 {
		capacity = 64
	}
	return &Reader{offsets: offsets, capacity: capacity}
}

func (r *Reader) ApplyRaw(id string, rawTemp, humidity float64) Reading {
	offset := 0.0
	if o, ok := r.offsets.OffsetFor(id); ok {
		offset = o.Value
	}
	reading := Reading{
		SensorID:    id,
		RawTemp:     rawTemp,
		DisplayTemp: rawTemp + offset,
		Humidity:    humidity,
		OffsetUsed:  offset,
	}
	r.mu.Lock()
	r.recent = append(r.recent, reading)
	if len(r.recent) > r.capacity {
		r.recent = r.recent[len(r.recent)-r.capacity:]
	}
	r.mu.Unlock()
	return reading
}

func (r *Reader) OffsetFor(id string) (Offset, bool) {
	return r.offsets.OffsetFor(id)
}

func (r *Reader) Revision() int {
	return r.offsets.Revision()
}

func (r *Reader) Recent(n int) []Reading {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 || n > len(r.recent) {
		n = len(r.recent)
	}
	out := make([]Reading, n)
	copy(out, r.recent[len(r.recent)-n:])
	return out
}

func (r *Reader) Last() (Reading, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.recent) == 0 {
		return Reading{}, false
	}
	return r.recent[len(r.recent)-1], true
}
