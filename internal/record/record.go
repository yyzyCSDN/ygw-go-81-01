package record

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"bwt/internal/model"
)

type Journal struct {
	mu    sync.Mutex
	dir   string
	count int
	phases map[model.ProcessPhase]int
	tanks  map[model.TankID]int
}

type Entry struct {
	TankID model.TankID
	Phase  model.ProcessPhase
	At     time.Time
	Hash   uint64
}

func NewJournal(dir string) *Journal {
	return &Journal{
		dir:    dir,
		phases: make(map[model.ProcessPhase]int),
		tanks:  make(map[model.TankID]int),
	}
}

func (j *Journal) Append(entry Entry) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	path := filepath.Join(j.dir, "treatment.log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return model.ErrRecordWrite
	}
	if _, err := file.WriteString(entry.render()); err != nil {
		return model.ErrRecordWrite
	}
	j.count++
	j.phases[entry.Phase]++
	j.tanks[entry.TankID]++
	return nil
}





func (j *Journal) Count() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.count
}

func (j *Journal) Path() string {
	return filepath.Join(j.dir, "treatment.log")
}

func (e Entry) render() string {
	return string(e.TankID) + " " + string(e.Phase) + " " + e.At.Format(time.RFC3339) + "\n"
}
