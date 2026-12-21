package scottie

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/imgutil"
	"github.com/pratiksingh94/chud/internal/sstv"
	"github.com/pratiksingh94/chud/internal/wav"
	"image"
	"image/color"
	"math"
)

// todo: S2 and M2 both have some ripples :(
// idk how to fix this
// fixed lmao

func (m Mode) Decode(inputPath, outputPath string, freqs []float64) error {
	w, err := wav.ReadWAV(inputPath)
	if err != nil {
		return err
	}

	samples, err := w.GetSamples()
	if err != nil {
		return err
	}

	sr := float64(w.SampleRate)
	if len(freqs) == 0 {
		freqs = dsp.EstimateFrequencies(samples, int(w.SampleRate))
	}

	lineStartSyncEnd, err := sstv.FindFirstLineSyncEnd(freqs, sr)
	if err != nil {
		return err
	}

	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	lineSamples := msToSamples(m.LineMs(), sr)
	pixelSamples := msToSamples(m.PixelMs(), sr)
	searchRadius := int(msToSamples(SyncSearchRadiusMs, sr))

	midSyncOffset := msToSamples(PorchMs+m.chanMs+PorchMs+m.chanMs+SyncMs, sr)
	lineStart := float64(lineStartSyncEnd)

	for y := 0; y < Height; y++ {
		if y > 0 {
			expectedMidSncyEnd := int(math.Round(lineStart + midSyncOffset))
			midSyncEnd := sstv.RefineSyncEdge(freqs, expectedMidSncyEnd, searchRadius)
			lineStart = float64(midSyncEnd) - midSyncOffset
		}

		decodeScanline(freqs, sr, lineStart, y, img, pixelSamples, m.chanMs)
		lineStart += lineSamples
	}

	return imgutil.SavePNG(outputPath, img)
}

func decodeScanline(freqs []float64, sr float64, lineStart float64, y int, img *image.RGBA, pixelSamples, chanMs float64) {
	// Top G
	cursor := lineStart + msToSamples(PorchMs, sr)
	gRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)

	// B
	cursor += msToSamples(chanMs+PorchMs, sr)
	bRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)

	// R
	cursor += msToSamples(chanMs+SyncMs+PorchMs, sr)
	rRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)

	for x := 0; x < Width; x++ {
		img.SetRGBA(x, y, color.RGBA{
			R: rRow[x],
			G: gRow[x],
			B: bRow[x],
			A: 255,
		})
	}
}

func msToSamples(ms, sr float64) float64 {
	return (ms / 1000.0) * sr
}
