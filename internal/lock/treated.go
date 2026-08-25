package lock

import "bwt/internal/model"

func (l *Interlock) IsTreated(id model.TankID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.treated[id]
}




