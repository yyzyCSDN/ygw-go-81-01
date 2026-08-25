package process

import (
	"context"

	"bwt/internal/lock"
	"bwt/internal/model"
)

func (s *Service) SetManualMode(manual bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.manual == manual {
		return model.ErrAlreadyManual
	}
	s.manual = manual
	if manual {
		s.auto = false
		if err := s.valves.CloseAll(); err != nil {
			return err
		}
		s.suspendAuto()
	} else {
		s.auto = true
		s.resumeAuto()
	}
	return nil
}

func (s *Service) suspendAuto() {
	s.queue = lock.NewDischargeQueue()
	s.appendRecord("", model.PhaseIdle)
}

func (s *Service) resumeAuto() {
	s.queue = lock.NewDischargeQueue()
}



func (s *Service) dispatchPending() error {
	snapshot := s.store.Snapshot()
	for _, tank := range snapshot.Tanks {
		if tank.State != model.TankTreated {
			continue
		}
		if err := s.valves.OpenDischarge(&tank, contextBackground()); err != nil {
			return err
		}
	}
	return nil
}

func contextBackground() context.Context {
	return context.Background()
}

type Monitor struct {
	service *Service
}

func NewMonitor(service *Service) *Monitor {
	return &Monitor{service: service}
}



func (m *Monitor) Snapshot() model.TankSnapshot {
	return m.service.Snapshot()
}

func (m *Monitor) PendingCount() int {
	snapshot := m.service.Snapshot()
	count := 0
	for _, tank := range snapshot.Tanks {
		if tank.State == model.TankPending {
			count++
		}
	}
	return count
}

func (m *Monitor) TreatedCount() int {
	snapshot := m.service.Snapshot()
	count := 0
	for _, tank := range snapshot.Tanks {
		if tank.State == model.TankTreated {
			count++
		}
	}
	return count
}
