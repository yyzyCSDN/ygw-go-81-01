package model

type Tank struct {
	ID     TankID
	State  TankState
	Phase  ProcessPhase
	Volume float64
}

type TankSnapshot struct {
	Revision int
	Tanks    map[TankID]Tank
}

func (s TankSnapshot) Clone() TankSnapshot {
	cloned := TankSnapshot{
		Revision: s.Revision,
		Tanks:    make(map[TankID]Tank, len(s.Tanks)),
	}
	for id, tank := range s.Tanks {
		cloned.Tanks[id] = tank
	}
	return cloned
}

func (s TankSnapshot) Tank(id TankID) (Tank, bool) {
	tank, ok := s.Tanks[id]
	return tank, ok
}
