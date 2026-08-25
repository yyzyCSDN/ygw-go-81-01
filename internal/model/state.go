package model

func (t Tank) CanTransition(next TankState) bool {
	switch t.State {
	case TankPending:
		return next == TankInjecting
	case TankInjecting:
		return next == TankTreating || next == TankError
	case TankTreating:
		return next == TankTreated || next == TankError
	case TankTreated:
		return next == TankDischarging
	case TankDischarging:
		return next == TankPending
	case TankError:
		return next == TankPending
	default:
		return false
	}
}

func (s TankState) String() string {
	return string(s)
}

func (p ProcessPhase) String() string {
	return string(p)
}

func (s FilterState) String() string {
	return string(s)
}

func (s ValveState) String() string {
	return string(s)
}

func (s InterlockState) String() string {
	return string(s)
}

func (s DischargeStandard) String() string {
	return string(s)
}


