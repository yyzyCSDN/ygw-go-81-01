package valve

import (
	"context"
	"sync"
	"time"

	"bwt/internal/model"
)

type Controller struct {
	mu             sync.Mutex
	valves         map[model.ValveID]*Valve
	confirmTimeout time.Duration
	confirmer      Confirmer
}

func NewController(confirmTimeout time.Duration, confirmer Confirmer) *Controller {
	return &Controller{
		valves:         make(map[model.ValveID]*Valve),
		confirmTimeout: confirmTimeout,
		confirmer:      confirmer,
	}
}

func (c *Controller) Register(id model.ValveID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.valves[id] = newValve(id, c.confirmTimeout, c.confirmer)
}

func (c *Controller) valve(id model.ValveID) (*Valve, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.valves[id]
	return value, ok
}

func (c *Controller) Open(id model.ValveID, ctx context.Context) error {
	value, ok := c.valve(id)
	if !ok {
		return model.ErrTankNotFound
	}
	return value.Open(ctx)
}

func (c *Controller) Close(id model.ValveID) error {
	value, ok := c.valve(id)
	if !ok {
		return model.ErrTankNotFound
	}
	return value.Close()
}

func (c *Controller) State(id model.ValveID) model.ValveState {
	value, ok := c.valve(id)
	if !ok {
		return model.ValveClosed
	}
	return value.State()
}

func (c *Controller) Position(id model.ValveID) model.ValvePosition {
	value, ok := c.valve(id)
	if !ok {
		return model.PositionClosed
	}
	return value.Position()
}

func (c *Controller) OpenDischarge(tank *model.Tank, ctx context.Context) error {
	if tank == nil {
		return model.ErrTankNotFound
	}
	if tank.State != model.TankTreated {
		return model.ErrDischargeBlocked
	}
	return c.Open(model.ValveID("discharge-"+string(tank.ID)), ctx)
}

func (c *Controller) Diagnostics(id model.ValveID) *Diagnostics {
	value, ok := c.valve(id)
	if !ok {
		return &Diagnostics{}
	}
	return value.Diagnostics()
}
