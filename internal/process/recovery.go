package process

import "bwt/internal/model"

func (s *Service) Recover(snapshot model.TankSnapshot) error {
	if len(snapshot.Tanks) == 0 {
		return model.ErrTankNotFound
	}
	s.store.Replace(snapshot)
	s.resyncLock(snapshot)
	s.last = snapshot.Clone()
	for _, tank := range snapshot.Tanks {
		if tank.State == model.TankTreated {
			s.restoreTreated(tank.ID)
		}
	}
	return nil
}
