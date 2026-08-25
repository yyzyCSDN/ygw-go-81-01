package lock

import (
	"context"
	"sync"
	"time"

	"bwt/internal/flow"
	"bwt/internal/model"
)

type StateStore interface {
	SaveTreated(id model.TankID, treated bool) error
	Treated(id model.TankID) bool
}

type Interlock struct {
	mu          sync.Mutex
	state       model.InterlockState
	treated     map[model.TankID]bool
	store       StateStore
	meter       *flow.Meter
	flowTimeout time.Duration
	zones       *ZoneTable
}

func NewInterlock(store StateStore, meter *flow.Meter, flowTimeout time.Duration) *Interlock {
	return &Interlock{
		state:       model.InterlockFree,
		treated:     make(map[model.TankID]bool),
		store:       store,
		meter:       meter,
		flowTimeout: flowTimeout,
		zones:       NewZoneTable(),
	}
}

func (l *Interlock) State() model.InterlockState {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state
}

func (l *Interlock) MarkTreated(id model.TankID) error {
	l.mu.Lock()
	l.state = model.InterlockLocked
	l.mu.Unlock()
	if err := l.persistTreated(id, true); err != nil {
		return err
	}
	l.syncTreated(id)
	return nil
}

func (l *Interlock) BlockDischarge(id model.TankID) error {
	if l.store != nil {
		if err := l.store.SaveTreated(id, false); err != nil {
			return err
		}
	}
	l.mu.Lock()
	delete(l.treated, id)
	l.state = model.InterlockLocked
	l.mu.Unlock()
	return nil
}

func (l *Interlock) SetStandard(standard model.DischargeStandard) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, rule := range l.zones.rules {
		rule.Standard = standard
		l.zones.rules[i] = rule
	}
}

func (l *Interlock) Lock(id model.TankID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.state = model.InterlockLocked
	return nil
}



func (l *Interlock) RequestDischarge(id model.TankID, ctx context.Context) error {
	if l.meter != nil {
		if !l.meter.AtOrAboveMinimum() {
			return model.ErrDischargeBlocked
		}
		if err := l.meter.WaitStable(ctx, l.meter.Minimum(), l.flowTimeout); err != nil {
			return model.ErrDischargeBlocked
		}
	}
	l.mu.Lock()
	l.state = model.InterlockLocked
	l.mu.Unlock()
	return nil
}

func (l *Interlock) waitForFlow(ctx context.Context) error {
	if l.meter == nil {
		return nil
	}
	if l.flowTimeout <= 0 {
		l.flowTimeout = time.Second
	}
	if !l.meter.AtOrAboveMinimum() {
		return model.ErrDischargeBlocked
	}
	if err := l.meter.WaitStable(ctx, l.meter.Minimum(), l.flowTimeout); err != nil {
		return model.ErrDischargeBlocked
	}
	return nil
}



func (l *Interlock) AddZone(rule model.ZoneRule) {
	l.zones.Add(rule)
}

func (l *Interlock) ZoneStandard(zone model.ZoneID) (model.DischargeStandard, bool) {
	return l.zones.Standard(zone)
}

func (l *Interlock) ZoneCount() int {
	return l.zones.Count()
}
