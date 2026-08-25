package lock

import "bwt/internal/model"

func (l *Interlock) IsTreated(id model.TankID) bool {
	if l.store != nil {
		return l.store.Treated(id)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.treated[id]
}

func (l *Interlock) persistTreated(id model.TankID, treated bool) error {
	if l.store != nil {
		if err := l.store.SaveTreated(id, treated); err != nil {
			return err
		}
	}
	return nil
}

func (l *Interlock) syncTreated(id model.TankID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.treated[id] = true
}
