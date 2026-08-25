package process

import "bwt/internal/model"

func (s *Service) Inject(id model.TankID) error {
	tank := s.store.Get(id)
	if tank == nil {
		return model.ErrTankNotFound
	}
	if tank.State != model.TankPending {
		return model.ErrDischargeBlocked
	}
	s.store.SetState(id, model.TankInjecting, model.PhaseInjecting)
	s.appendRecord(id, model.PhaseInjecting)
	return nil
}
