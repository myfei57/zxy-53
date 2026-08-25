package fire

import "sync"

type Detector struct {
	mu    sync.Mutex
	smoke bool
}

func (d *Detector) Detect() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.smoke = true
}

func (d *Detector) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.smoke = false
}

func (d *Detector) Smoke() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.smoke
}

func (d *Detector) Summary() map[string]string {
	d.mu.Lock()
	defer d.mu.Unlock()
	value := "false"
	if d.smoke {
		value = "true"
	}
	return map[string]string{"smoke": value}
}
