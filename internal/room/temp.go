package room

type CoolingModel struct {
	Threshold float64
}

func NewCoolingModel(threshold float64) CoolingModel {
	return CoolingModel{Threshold: threshold}
}

func (m CoolingModel) TempAt(running int) float64 {
	switch {
	case running >= 2:
		return 26
	case running == 1:
		return 28
	default:
		return 34
	}
}

func (m CoolingModel) AlarmAt(temp float64) bool {
	return temp >= m.Threshold
}

func (m CoolingModel) Evaluate(running int) (float64, bool) {
	temp := m.TempAt(running)
	return temp, m.AlarmAt(temp)
}
