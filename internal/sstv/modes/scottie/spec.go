package scottie

import "github.com/pratiksingh94/chud/internal/sstv"

const (
	Width      = 320
	Height     = 256
	SampleRate = 44100

	SyncFreq  = 1200.0
	PorchFreq = 1500.0
	BlackFreq = 1500.0
	FreqRange = 800.0

	SyncMs  = 9.0
	PorchMs = 1.5

	SyncSearchRadiusMs = 3.0
)

type Mode struct {
	name                 string
	vis                  uint8
	chanMs               float64
	estimatedDurationSec int
}

var S1 = Mode{
	name:                 "scottie-s1",
	vis:                  60,
	chanMs:               138.240,
	estimatedDurationSec: 112,
}

var S2 = Mode{
	name:                 "scottie-s2",
	vis:                  56,
	chanMs:               88.064,
	estimatedDurationSec: 73,
}

func init() {
	sstv.Register(S1)
	sstv.Register(S2)
}

func (m Mode) Name() string {
	return m.name
}

func (m Mode) VIS() uint8 {
	return m.vis
}

func (m Mode) PixelMs() float64 {
	return m.chanMs / Width
}

func (m Mode) LineMs() float64 {
	return 2*PorchMs + 3*m.chanMs + SyncMs + PorchMs
}

func (m Mode) Info() sstv.ModeInfo {
	return sstv.ModeInfo{
		Name:        m.name,
		VIS:         m.vis,
		Width:       Width,
		Height:      Height,
		ColorSpace:  "RGB",
		SampleRate:  SampleRate,
		DurationSec: m.estimatedDurationSec,
		SyncMs:      SyncMs,
		PorchMs:     PorchMs,
		LineMs:      m.LineMs(),
	}
}
