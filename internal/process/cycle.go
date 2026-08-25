package process

import "bwt/internal/model"

func (s *Service) Cycle(id model.TankID) error {
	tank := s.store.Get(id)
	if tank == nil {
		return model.ErrTankNotFound
	}
	if !tank.CanTransition(model.TankInjecting) {
		return model.ErrDischargeBlocked
	}
	if err := s.Inject(id); err != nil {
		return err
	}
	if err := s.Treat(id); err != nil {
		return err
	}
	if err := s.Discharge(id); err != nil {
		return err
	}
	s.queue.Enqueue(id)
	return nil
}

func (s *Service) Backwash() error {
	if s.watch == nil || !s.watch.ShouldBackwash() {
		return model.ErrFilterNotClogged
	}
	return s.filter.Backwash()
}

func (s *Service) ValidateDose(dose int) bool {
	return s.uv.ValidateDose(dose)
}

func (s *Service) QueueSize() int {
	return s.queue.Size()
}

func (s *Service) SampledFlow() float64 {
	return s.sampler.Collect()
}
