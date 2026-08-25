package process

import "bwt/internal/model"

func (s *Service) Recover(snapshot model.TankSnapshot) error {
	s.store.Replace(s.last)
	s.resyncLock(s.last)
	s.last = s.last.Clone()
	return nil
}
