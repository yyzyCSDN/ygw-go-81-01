package process

import "bwt/internal/model"

func (s *Service) SetDischargeStandard(standard model.DischargeStandard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.standard == standard {
		return model.ErrStandardUnchanged
	}
	s.standard = standard
	return nil
}

func (s *Service) Standard() model.DischargeStandard {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.standard
}






