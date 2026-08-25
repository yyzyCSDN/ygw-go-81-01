package filter

type Watch struct {
	unit      *Unit
	threshold float64
}

func NewWatch(unit *Unit, threshold float64) *Watch {
	return &Watch{unit: unit, threshold: threshold}
}



func (w *Watch) ShouldBackwash() bool {
	return w.unit.IsClogged() && w.unit.DifferentialPressure() >= w.threshold
}

