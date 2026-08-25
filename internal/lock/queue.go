package lock

import (
	"sync"

	"bwt/internal/model"
)

type DischargeQueue struct {
	mu      sync.Mutex
	order   []model.TankID
	pending map[model.TankID]bool
}

func NewDischargeQueue() *DischargeQueue {
	return &DischargeQueue{pending: make(map[model.TankID]bool)}
}

func (q *DischargeQueue) Enqueue(id model.TankID) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pending[id] {
		return false
	}
	q.pending[id] = true
	q.order = append(q.order, id)
	return true
}

func (q *DischargeQueue) Size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.order)
}
