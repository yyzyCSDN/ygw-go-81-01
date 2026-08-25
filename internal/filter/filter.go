package filter

import (
	"sync"
	"time"

	"bwt/internal/model"
)

type Unit struct {
	mu                 sync.Mutex
	state              model.FilterState
	clogThreshold      float64
	backwashCount      int
	lastBackwash       time.Time
	backwashListeners  []func() error
	history            *PressureHistory
	sediment           *SedimentTracker
}

func NewUnit(clogThreshold float64) *Unit {
	return &Unit{
		state:         model.FilterOnline,
		clogThreshold: clogThreshold,
		history:       NewPressureHistory(64),
		sediment:      NewSedimentTracker(0.05),
	}
}

func (u *Unit) State() model.FilterState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *Unit) IsClogged() bool {
	return u.State() == model.FilterClogged
}

func (u *Unit) ObservePressure(pressure float64) model.FilterState {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.history.Record(pressure)
	u.sediment.Record(pressure)
	if pressure >= u.clogThreshold {
		u.state = model.FilterClogged
	}
	return u.state
}

func (u *Unit) DifferentialPressure() float64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.history.Max() - u.history.Latest()
}

func (u *Unit) PressureHistory() *PressureHistory {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.history
}

func (u *Unit) Sediment() *SedimentTracker {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.sediment
}

func (u *Unit) AddBackwashListener(listener func() error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.backwashListeners = append(u.backwashListeners, listener)
}

func (u *Unit) BackwashCount() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.backwashCount
}



func (u *Unit) BeginBackwash() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state != model.FilterClogged {
		return model.ErrFilterNotClogged
	}
	u.state = model.FilterBackwashing
	return nil
}

func (u *Unit) CompleteBackwash() error {
	u.mu.Lock()
	if u.state != model.FilterBackwashing {
		u.mu.Unlock()
		return model.ErrFilterNotClogged
	}
	u.state = model.FilterOnline
	u.backwashCount++
	u.lastBackwash = time.Now()
	// Snapshot listeners under the lock so backwash completion can notify
	// subscribers (e.g. the flow meter cache) without holding the unit lock
	// while invoking them. Without this the cached filter state is never
	// invalidated and readers keep observing the pre-backwash "clogged" value.
	listeners := make([]func() error, len(u.backwashListeners))
	copy(listeners, u.backwashListeners)
	u.mu.Unlock()
	for _, listener := range listeners {
		_ = listener()
	}
	return nil
}

func (u *Unit) Backwash() error {
	if err := u.BeginBackwash(); err != nil {
		return err
	}
	return u.CompleteBackwash()
}
