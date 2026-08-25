package process

import (
	"sync"

	"bwt/internal/model"
)

type TankStore struct {
	mu       sync.Mutex
	tanks    map[model.TankID]*model.Tank
	revision int
}

func NewTankStore() *TankStore {
	return &TankStore{tanks: make(map[model.TankID]*model.Tank)}
}

func (s *TankStore) Register(id model.TankID, volume float64) *model.Tank {
	s.mu.Lock()
	defer s.mu.Unlock()
	tank := &model.Tank{ID: id, State: model.TankPending, Phase: model.PhaseIdle, Volume: volume}
	s.tanks[id] = tank
	s.revision++
	return tank
}

func (s *TankStore) Get(id model.TankID) *model.Tank {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tanks[id]
}

func (s *TankStore) Snapshot() model.TankSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := model.TankSnapshot{Revision: s.revision, Tanks: make(map[model.TankID]model.Tank, len(s.tanks))}
	for id, tank := range s.tanks {
		snapshot.Tanks[id] = *tank
	}
	return snapshot
}

func (s *TankStore) Replace(snapshot model.TankSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revision = snapshot.Revision
	s.tanks = make(map[model.TankID]*model.Tank, len(snapshot.Tanks))
	for id, tank := range snapshot.Tanks {
		copied := tank
		s.tanks[id] = &copied
	}
}

func (s *TankStore) SetState(id model.TankID, state model.TankState, phase model.ProcessPhase) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	tank, ok := s.tanks[id]
	if !ok {
		return false
	}
	tank.State = state
	tank.Phase = phase
	s.revision++
	return true
}

func (s *TankStore) Revision() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.revision
}
