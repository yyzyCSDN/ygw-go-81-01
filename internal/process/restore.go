package process

import "bwt/internal/model"

func (s *Service) resyncLock(snapshot model.TankSnapshot) {
	for id, tank := range snapshot.Tanks {
		if tank.State == model.TankTreated {
			_ = s.lock.MarkTreated(id)
			continue
		}
		_ = s.lock.BlockDischarge(id)
	}
}

func (s *Service) restoreTreated(id model.TankID) {
	s.appendRecord(id, model.PhaseTreating)
}
