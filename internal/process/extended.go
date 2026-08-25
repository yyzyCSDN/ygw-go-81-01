package process

import (
	"sort"

	"bwt/internal/model"
	"bwt/internal/record"
)

func (s *Service) ObservePressure(pressure float64) model.FilterState {
	return s.filter.ObservePressure(pressure)
}

func (s *Service) SetFlow(value float64) {
	s.flow.SetFlow(value)
}

func (s *Service) SetMinimumFlow(value float64) {
	s.flow.SetMinimum(value)
}

func (s *Service) ResetTank(id model.TankID) error {
	if !s.store.SetState(id, model.TankPending, model.PhaseIdle) {
		return model.ErrTankNotFound
	}
	s.appendRecord(id, model.PhaseIdle)
	return nil
}

func (s *Service) TransitionTank(id model.TankID, next model.TankState) bool {
	tank := s.store.Get(id)
	if tank == nil {
		return false
	}
	return tank.Transition(next)
}

func (s *Service) AllTanks() []model.Tank {
	snapshot := s.store.Snapshot()
	list := make(model.TankList, 0, len(snapshot.Tanks))
	for _, tank := range snapshot.Tanks {
		list = append(list, tank)
	}
	sort.Sort(list)
	return list
}



func (s *Service) CloseValves() error {
	return s.valves.CloseAll()
}

func (s *Service) AuthorizeDischarge(zone model.ZoneID, flowRate float64, dose int) bool {
	return s.lock.Authorized(zone, flowRate, dose)
}

func (s *Service) RecordSummary() record.Summary {
	return s.record.Summarize()
}

func (s *Service) ValveCount() int {
	return s.valves.ValveCount()
}

func (s *Service) FilterThreshold() float64 {
	return s.filter.ClogThreshold()
}

func (s *Service) DoseForVolume(volume float64) int {
	return s.uv.ApplyVolume(volume)
}

func (s *Service) RemainingDose(target int) int {
	return s.uv.RemainingDose(target)
}
