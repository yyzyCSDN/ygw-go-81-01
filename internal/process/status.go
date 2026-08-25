package process

import "bwt/internal/model"

type StatusSnapshot struct {
	Standard     model.DischargeStandard
	Auto         bool
	Manual       bool
	TankCount    int
	TreatedCount int
	QueueSize    int
}

func (s *Service) Status() StatusSnapshot {
	snapshot := s.store.Snapshot()
	treated := 0
	for _, tank := range snapshot.Tanks {
		if tank.State == model.TankTreated {
			treated++
		}
	}
	return StatusSnapshot{
		Standard:     s.Standard(),
		Auto:         s.IsAuto(),
		Manual:       s.IsManual(),
		TankCount:    len(snapshot.Tanks),
		TreatedCount: treated,
		QueueSize:    s.queue.Size(),
	}
}
