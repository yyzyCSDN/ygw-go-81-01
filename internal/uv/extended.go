package uv

import "bwt/internal/model"

func (u *Unit) ApplyVolume(volume float64) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	dose := model.TotalDose(u.sequence)
	u.applied += int(volume)
	return dose * int(volume)
}

func (u *Unit) RemainingDose(target int) int {
	current := u.CurrentDose()
	if current >= target {
		return 0
	}
	return target - current
}
