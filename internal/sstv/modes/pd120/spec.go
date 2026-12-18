package pd120

import "chud/internal/sstv"

const (
	Width      = 640
	Height     = 480
	LinePair   = Height / 2
	SampleRate = 44100

	SyncFreq  = 1200.0
	PorchFreq = 1500.0
	BlackFreq = 1500.0
	FreqRange = 800.0

	SyncMs           = 20.0
	PorchMs          = 2.08
	ChanMs           = 121.6
	PixelMs          = ChanMs / Width
	PairsMs          = SyncMs + PorchMs + 4*ChanMs
	SyncSearchRadius = 4.0
)

type Mode struct {
	name                 string
	vis                  uint8
	estimatedDurationSec int
}

var PD120 = Mode{
	name:                 "pd-120",
	vis:                  95,
	estimatedDurationSec: 126,
}

func init() {
	sstv.Register(PD120)
}

func (m Mode) Name() string {
	return m.name
}

func (m Mode) VIS() uint8 {
	return m.vis
}
