package model

func (t *Tank) Transition(next TankState) bool {
	if !t.CanTransition(next) {
		return false
	}
	t.State = next
	switch next {
	case TankInjecting:
		t.Phase = PhaseInjecting
	case TankTreating:
		t.Phase = PhaseTreating
	case TankDischarging:
		t.Phase = PhaseDischarging
	case TankTreated:
		t.Phase = PhaseIdle
	case TankError:
		t.Phase = PhaseIdle
	}
	return true
}

type TankList []Tank

func (l TankList) Len() int {
	return len(l)
}

func (l TankList) Less(i, j int) bool {
	return l[i].ID < l[j].ID
}

func (l TankList) Swap(i, j int) {
	l[i], l[j] = l[j], l[i]
}
