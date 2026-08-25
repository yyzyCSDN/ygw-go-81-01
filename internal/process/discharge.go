package process

import "bwt/internal/model"

type DischargeCoordinator struct {
	service *Service
}

func NewDischargeCoordinator(service *Service) *DischargeCoordinator {
	return &DischargeCoordinator{service: service}
}

func (d *DischargeCoordinator) Execute(id model.TankID, zone model.ZoneID) error {
	tank := d.service.store.Get(id)
	if tank == nil {
		return model.ErrTankNotFound
	}
	if tank.State != model.TankTreated {
		return model.ErrDischargeBlocked
	}
	flowRate := d.service.flow.Current()
	dose := d.service.uv.CurrentDose()
	if !d.service.lock.Authorized(zone, flowRate, dose) {
		return model.ErrDischargeBlocked
	}
	if err := d.service.Discharge(id); err != nil {
		return err
	}
	return nil
}




