package valve

import (
	"bwt/internal/model"
)

type Manifold struct {
	controller *Controller
	injection  model.ValveID
	discharge  model.ValveID
}

func NewManifold(controller *Controller, injection, discharge model.ValveID) *Manifold {
	return &Manifold{controller: controller, injection: injection, discharge: discharge}
}









func (m *Manifold) DischargeState() model.ValveState {
	return m.controller.State(m.discharge)
}

