package uv

type LampHealth struct {
	rated     float64
	runHours  int
	intensity float64
}

func NewLampHealth(rated float64) *LampHealth {
	return &LampHealth{rated: rated, intensity: rated}
}

func (h *LampHealth) RecordRun(hours int) {
	h.runHours += hours
	h.intensity = h.rated * (1 - float64(h.runHours)/float64(h.ratedLifetime()))
	if h.intensity < 0 {
		h.intensity = 0
	}
}

func (h *LampHealth) Intensity() float64 {
	return h.intensity
}

func (h *LampHealth) NeedsReplacement() bool {
	return h.intensity < h.rated*0.7
}



func (h *LampHealth) ratedLifetime() int {
	return 9000
}
