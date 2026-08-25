package valve

import (
	"context"
	"sync"
	"time"

	"bwt/internal/model"
)

type Confirmer interface {
	Confirm(id model.ValveID, want model.ValvePosition) error
}

type Valve struct {
	id             model.ValveID
	state          model.ValveState
	position       model.ValvePosition
	confirmTimeout time.Duration
	confirmer      Confirmer
	mu             sync.Mutex
	cancel         context.CancelFunc
	waitDone       chan struct{}
	diagnostics    *Diagnostics
}

func newValve(id model.ValveID, timeout time.Duration, confirmer Confirmer) *Valve {
	return &Valve{
		id:             id,
		state:          model.ValveClosed,
		position:       model.PositionClosed,
		confirmTimeout: timeout,
		confirmer:      confirmer,
		diagnostics:    &Diagnostics{},
	}
}

func (v *Valve) State() model.ValveState {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.state
}

func (v *Valve) Position() model.ValvePosition {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.position
}



func (v *Valve) Open(ctx context.Context) error {
	v.mu.Lock()
	if v.state == model.ValveOpen {
		v.mu.Unlock()
		return nil
	}
	if v.state == model.ValveOpening {
		v.mu.Unlock()
		return nil
	}
	v.state = model.ValveOpening
	v.mu.Unlock()
	return v.waitForConfirm(ctx, model.PositionOpen, model.ValveOpen)
}

func (v *Valve) Close() error {
	v.mu.Lock()
	if v.state == model.ValveClosed {
		v.mu.Unlock()
		return nil
	}
	v.state = model.ValveClosing
	v.mu.Unlock()
	return v.waitForConfirm(context.Background(), model.PositionClosed, model.ValveClosed)
}

func (v *Valve) waitForConfirm(ctx context.Context, want model.ValvePosition, success model.ValveState) error {
	waitCtx, cancel := context.WithTimeout(ctx, v.confirmTimeout)
	done := make(chan error, 1)
	waitDone := make(chan struct{})
	v.mu.Lock()
	v.cancel = cancel
	v.waitDone = waitDone
	v.mu.Unlock()
	go func() {
		defer close(waitDone)
		err := v.confirmer.Confirm(v.id, want)
		select {
		case done <- err:
		case <-waitCtx.Done():
		}
	}()
	select {
	case err := <-done:
		v.finishWait(err, want, success)
		return err
	case <-waitCtx.Done():
		cancel()
		v.resetAfterTimeout(want)
		v.drainConfirm(done)
		return model.ErrValveTimeout
	}
}

func (v *Valve) finishWait(err error, want model.ValvePosition, success model.ValveState) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err != nil {
		v.state = model.ValveClosed
		v.position = model.PositionClosed
		return
	}
	v.state = success
	v.position = want
	if success == model.ValveOpen {
		v.diagnostics.RecordOpen()
	} else {
		v.diagnostics.RecordClose()
	}
}




func (v *Valve) Diagnostics() *Diagnostics {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.diagnostics
}
