package record

import "bwt/internal/model"

type Summary struct {
	Entries int
	Phases  map[model.ProcessPhase]int
	Tanks   map[model.TankID]int
}

func (j *Journal) Summarize() Summary {
	j.mu.Lock()
	defer j.mu.Unlock()
	phases := make(map[model.ProcessPhase]int, len(j.phases))
	for phase, count := range j.phases {
		phases[phase] = count
	}
	tanks := make(map[model.TankID]int, len(j.tanks))
	for tank, count := range j.tanks {
		tanks[tank] = count
	}
	return Summary{
		Entries: j.count,
		Phases:  phases,
		Tanks:   tanks,
	}
}
