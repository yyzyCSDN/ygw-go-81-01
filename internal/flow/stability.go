package flow

import (
	"context"
	"time"

	"bwt/internal/model"
)

func (m *Meter) WaitStable(ctx context.Context, min float64, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = time.Second
	}
	deadline := time.Now().Add(timeout)
	for {
		if m.Current() >= min {
			return nil
		}
		if !time.Now().Before(deadline) {
			return model.ErrFlowUnstable
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}
