package quota

import "math"

func ComputePUE(totalKW, baselineKW float64) float64 {
	if baselineKW <= 0 {
		return 0
	}
	return math.Round(totalKW/baselineKW*100) / 100
}

func Efficiency(pue float64) float64 {
	if pue <= 0 {
		return 0
	}
	return math.Round(1/pue*100) / 100
}
