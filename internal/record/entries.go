package record

import (
	"os"
	"strings"
	"time"

	"bwt/internal/model"
)

func (j *Journal) Load() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	data, err := os.ReadFile(j.Path())
	if err != nil {
		return nil
	}
	lines := strings.Split(string(data), "\n")
	entries := make([]Entry, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if entry, ok := ParseEntry(line); ok {
			entries = append(entries, entry)
		}
	}
	return entries
}

func ParseEntry(line string) (Entry, bool) {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return Entry{}, false
	}
	at, err := time.Parse(time.RFC3339, parts[2])
	if err != nil {
		return Entry{}, false
	}
	return Entry{
		TankID: model.TankID(parts[0]),
		Phase:  model.ProcessPhase(parts[1]),
		At:     at,
	}, true
}


