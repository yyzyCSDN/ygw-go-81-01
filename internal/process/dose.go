package process

import "bwt/internal/model"

func (s *Service) SetDischargeStandard(standard model.DischargeStandard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.standard == standard {
		return model.ErrStandardUnchanged
	}
	s.standard = standard
	s.recomputeDose(standard)
	s.resyncZones(standard)
	s.recordStandardChange(standard)
	return nil
}

func (s *Service) Standard() model.DischargeStandard {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.standard
}

func (s *Service) recomputeDose(standard model.DischargeStandard) {
	sequence := model.DoseSequence(standard)
	s.uv.ApplySequence(sequence)
	s.lock.SetStandard(standard)
}

func (s *Service) resyncZones(standard model.DischargeStandard) {
	for _, zone := range s.zones.List() {
		s.lock.AddZone(model.ZoneRule{
			Zone:     zone.ID,
			Standard: standard,
		})
	}
}

func (s *Service) recordStandardChange(standard model.DischargeStandard) {
	s.appendRecord("", model.PhaseIdle)
}
