package filter

import "bwt/internal/model"

func (u *Unit) ClogThreshold() float64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.clogThreshold
}



func (u *Unit) ObserveSeries(pressures []float64) model.FilterState {
	var state model.FilterState
	for _, pressure := range pressures {
		state = u.ObservePressure(pressure)
	}
	return state
}

func (u *Unit) BackwashRequired(pressure float64) bool {
	return pressure >= u.ClogThreshold() && !u.IsClogged()
}
