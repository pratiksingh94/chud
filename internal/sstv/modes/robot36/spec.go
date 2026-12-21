package robot36

import "github.com/pratiksingh94/chud/internal/sstv"

const (
	ModeName       = "robot-36"
	VISCode  uint8 = 8

	Width      = 320
	Height     = 240
	SampleRate = 44100

	SyncFreq      = 1200.0
	SyncPorchFreq = 1500.0
	EvenSepFreq   = 1500.0
	OddSepFreq    = 2300.0
	PorchFreq     = 1900.0
	BlackFreq     = 1500.0
	FreqRange     = 800.0

	SyncMs             = 9.0
	SyncPorchMs        = 3.0
	YMs                = 88.0
	SepMs              = 4.5
	PorchMs            = 1.5
	ChromaMs           = 44.0
	YPixelMs           = YMs / Width
	ChromaPixelMs      = ChromaMs / Width
	LineMs             = SyncMs + SyncPorchMs + YMs + SepMs + PorchMs + ChromaMs
	SyncSearchRadiusMs = 3.0
	EstimatedDuration  = 38
)

type Mode struct {
	name                 string
	vis                  uint8
	estimatedDurationSec int
}

var R36 = Mode{
	name:                 "robot-36",
	vis:                  8,
	estimatedDurationSec: 38,
}

func init() {
	sstv.Register(R36)
}

func (m Mode) Name() string {
	return m.name
}

func (m Mode) VIS() uint8 {
	return m.vis
}

func (m Mode) Info() sstv.ModeInfo {
	return sstv.ModeInfo{
		Name:        m.name,
		VIS:         m.vis,
		Width:       Width,
		Height:      Height,
		ColorSpace:  "YCbCr 4:2:0",
		SampleRate:  SampleRate,
		DurationSec: m.estimatedDurationSec,
		SyncMs:      SyncMs,
		PorchMs:     PorchMs,
		LineMs:      LineMs,
	}
}
