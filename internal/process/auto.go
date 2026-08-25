package process

import "bwt/internal/model"

func (s *Service) AutoTick() error {
	s.mu.Lock()
	auto := s.auto
	s.mu.Unlock()
	if !auto {
		return model.ErrManualOverride
	}
	return s.dispatchPending()
}
