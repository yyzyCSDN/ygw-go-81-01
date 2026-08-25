package record

import (
	"time"

	"github.com/cespare/xxhash/v2"

	"bwt/internal/model"
)

func HashEntry(tankID model.TankID, phase model.ProcessPhase, at time.Time) uint64 {
	digest := xxhash.New()
	digest.WriteString(string(tankID))
	digest.WriteString(string(phase))
	digest.WriteString(at.Format(time.RFC3339))
	return digest.Sum64()
}

func NewEntry(tankID model.TankID, phase model.ProcessPhase) Entry {
	at := time.Now()
	return Entry{
		TankID: tankID,
		Phase:  phase,
		At:     at,
		Hash:   HashEntry(tankID, phase, at),
	}
}
