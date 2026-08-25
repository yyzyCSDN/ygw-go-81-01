package uv

import (
	"sync"

	"bwt/internal/model"
)

type Unit struct {
	mu       sync.Mutex
	sequence []model.DoseStep
	applied  int
	failed   bool
	health   *LampHealth
}

func NewUnit() *Unit {
	return &Unit{
		sequence: model.DoseSequence(model.StandardNearCoast),
		health:   NewLampHealth(1000),
	}
}

func (u *Unit) Start() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.failed {
		return model.ErrTreatmentFailed
	}
	return nil
}

func (u *Unit) SetFailed(failed bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.failed = failed
}

func (u *Unit) ApplySequence(sequence []model.DoseStep) {
	u.mu.Lock()
	defer u.mu.Unlock()
	// 切换排放标准时，剂量序列必须整体替换为新标准对应的序列，
	// 不能在旧序列上叠加，否则 UV 单元读到的会是叠加后的旧剂量。
	u.sequence = make([]model.DoseStep, len(sequence))
	copy(u.sequence, sequence)
}

func (u *Unit) CurrentDose() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return model.TotalDose(u.sequence)
}

func (u *Unit) Treat(volume float64) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	power := model.TotalDose(u.sequence)
	u.applied += int(volume)
	u.health.RecordRun(1)
	return power
}

func (u *Unit) Applied() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.applied
}

func (u *Unit) Health() *LampHealth {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.health
}
