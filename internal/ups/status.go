package ups

import "strconv"

type Status struct {
	ID       string
	Name     string
	Path     string
	Bypass   bool
	Inverter bool
	Steps    int
}

func Snapshot(u *Unit) Status {
	bypass, inverter := Outputs(u)
	return Status{
		ID:       u.ID,
		Name:     u.Name,
		Path:     CurrentPath(u),
		Bypass:   bypass,
		Inverter: inverter,
		Steps:    len(History(u)),
	}
}

func Summary(u *Unit) map[string]string {
	status := Snapshot(u)
	return map[string]string{
		"id":       status.ID,
		"name":     status.Name,
		"path":     status.Path,
		"bypass":   strconv.FormatBool(status.Bypass),
		"inverter": strconv.FormatBool(status.Inverter),
		"steps":    strconv.Itoa(status.Steps),
	}
}
