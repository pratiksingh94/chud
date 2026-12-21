package martin

import "github.com/pratiksingh94/chud/internal/sstv"

const (
	Width      = 320
	Height     = 256
	SampleRate = 44100

	SyncFreq  = 1200.0
	PorchFreq = 1500.0
	BlackFreq = 1500.0
	FreqRange = 800.0

	SyncMs  = 4.862
	PorchMs = 0.572

	SyncSearchRadiusMs = 3.0
)

type Mode struct {
	name                 string
	vis                  uint8
	chanMs               float64
	estimatedDurationSec int
}

var M1 = Mode{
	name:                 "martin-m1",
	vis:                  44,
	chanMs:               146.432,
	estimatedDurationSec: 116,
}

var M2 = Mode{
	name:                 "martin-m2",
	vis:                  40,
	chanMs:               73.216,
	estimatedDurationSec: 60,
}

func init() {
	sstv.Register(M1)
	sstv.Register(M2)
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
	return SyncMs + PorchMs + 3*(m.chanMs+PorchMs)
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
