package lock_test

import (
	"errors"
	"testing"
	"time"

	"bwt/internal/lock"
	"bwt/internal/model"
)

type failingStore struct{}

func (failingStore) SaveTreated(id model.TankID, treated bool) error {
	return errors.New("writeback failed")
}

func (failingStore) Treated(id model.TankID) bool {
	return false
}

func TestTreatDoneWritebackErrorNotSwallowed(t *testing.T) {
	interlock := lock.NewInterlock(failingStore{}, nil, time.Second)
	if err := interlock.MarkTreated("T1"); err == nil {
		t.Fatal("writeback failure must be reported")
	}
}