package lock_test

import (
	"context"
	"testing"
	"time"

	"bwt/internal/flow"
	"bwt/internal/lock"
	"bwt/internal/model"
)

type okStore struct{}

func (okStore) SaveTreated(id model.TankID, treated bool) error {
	return nil
}

func (okStore) Treated(id model.TankID) bool {
	return true
}

func TestFlowWaitTimeoutHandled(t *testing.T) {
	meter := flow.NewMeter(180)
	meter.SetFlow(10)
	interlock := lock.NewInterlock(okStore{}, meter, 40*time.Millisecond)
	if err := interlock.RequestDischarge("T1", context.Background()); err == nil {
		t.Fatal("flow wait timeout must block discharge")
	}
}