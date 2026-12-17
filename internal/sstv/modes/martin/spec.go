package martin

import "chud/internal/sstv"

const (
	ModeName = "martin-m1"

	VISCode uint8 = 44

	Width      = 320
	Height     = 256
	SampleRate = 44100

	SyncFreq  = 1200.0
	PorchFreq = 1500.0
	BlackFreq = 1500.0
	FreqRange = 800.0

	SyncMs  = 4.862
	PorchMs = 0.572
	ChanMs  = 146.432
	PixelMs = ChanMs / Width // 0.4576 ms per pixel, yo lowk grey code k-map index ahhh
	LineMs  = SyncMs + PorchMs + 3*(ChanMs+PorchMs)

	SyncSearchRadiusMs   = 3.0
	EstimatedDurationSec = 116
)

type M1 struct{}

func init() {
	sstv.Register(M1{})
}

func (M1) Name() string {
	return ModeName
}

func (M1) VIS() uint8 {
	return VISCode
}
