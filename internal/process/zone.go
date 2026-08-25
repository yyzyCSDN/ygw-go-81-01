package process

import (
	"bwt/internal/model"
	"bwt/internal/record"
)

func (s *Service) AddZone(rule model.ZoneRule) {
	s.lock.AddZone(rule)
}

func (s *Service) ZoneStandard(zone model.ZoneID) (model.DischargeStandard, bool) {
	return s.lock.ZoneStandard(zone)
}

func (s *Service) RegisterZone(zone model.Zone) {
	s.zones.Add(zone)
}

func (s *Service) ListZones() []model.Zone {
	return s.zones.List()
}

func (s *Service) ZoneCount() int {
	return s.zones.Count()
}

func (s *Service) Coordinator() *DischargeCoordinator {
	return NewDischargeCoordinator(s)
}

func (s *Service) LoadEntries() []record.Entry {
	return s.record.Load()
}
