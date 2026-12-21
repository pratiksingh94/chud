package martin

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/imgutil"
	"github.com/pratiksingh94/chud/internal/sstv"
	"github.com/pratiksingh94/chud/internal/wav"
	"image"
	"image/color"
	"math"
)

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

	syncEnd, err := sstv.FindFirstLineSyncEnd(freqs, sr)
	if err != nil {
		return err
	}

	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	lineSamples := msToSamples(m.LineMs(), sr)
	searchRadius := int(msToSamples(SyncSearchRadiusMs, sr))

	for y := 0; y < Height; y++ {
		if y > 0 {
			expected := syncEnd + int(math.Round(lineSamples))
			syncEnd = sstv.RefineSyncEdge(freqs, expected, searchRadius)
		}

		decodeScanline(freqs, sr, syncEnd, y, img, m.PixelMs(), m.chanMs)
	}

	return imgutil.SavePNG(outputPath, img)
}

func decodeScanline(freqs []float64, sr float64, syncEnd, y int, img *image.RGBA, pixelMs, chanMs float64) {
	cursor := float64(syncEnd) + msToSamples(PorchMs, sr)
	pixelSamples := msToSamples(pixelMs, sr)
	chanStep := msToSamples(chanMs+PorchMs, sr)

	gRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)
	cursor += chanStep

	bRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)
	cursor += chanStep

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
