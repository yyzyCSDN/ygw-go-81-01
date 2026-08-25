package process

import "bwt/internal/model"

func (s *Service) ObserveSeries(pressures []float64) model.FilterState {
	return s.filter.ObserveSeries(pressures)
}

func (s *Service) BackwashIfRequired(pressure float64) bool {
	if !s.filter.BackwashRequired(pressure) {
		return false
	}
	return s.filter.Backwash() == nil
}

func (s *Service) MonitorPressure(pressure float64) bool {
	return s.filter.ObservePressure(pressure) == model.FilterClogged
}
