package process

import "bwt/internal/model"

func (s *Service) resyncLock(snapshot model.TankSnapshot) {
	for id, tank := range snapshot.Tanks {
		if tank.State == model.TankTreated {
			s.lock.Lock(id)
		}
	}
}


