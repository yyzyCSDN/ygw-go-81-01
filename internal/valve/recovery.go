package valve

import "bwt/internal/model"

func (v *Valve) drainConfirm(done chan error) {
	select {
	case <-done:
	default:
	}
}

func (v *Valve) resetAfterTimeout(want model.ValvePosition) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.state = model.ValveClosed
	v.position = model.PositionClosed
	v.cancel = nil
	v.diagnostics.RecordTimeout()
}
