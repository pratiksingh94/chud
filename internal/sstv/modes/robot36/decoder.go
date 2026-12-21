package robot36

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/imgutil"
	"github.com/pratiksingh94/chud/internal/sstv"
	"github.com/pratiksingh94/chud/internal/wav"
	"image"
	"image/color"
	"math"
)

func (Mode) Decode(inputPath, outputPath string, freqs []float64) error {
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

	lineSamples := msToSamples(LineMs, sr)
	yPixelSamples := msToSamples(YPixelMs, sr)
	cPixelSamples := msToSamples(ChromaPixelMs, sr)
	searchRadius := int(msToSamples(SyncSearchRadiusMs, sr))

	var yRows [Height][Width]uint8
	var crRows [Height][Width]uint8
	var cbRows [Height][Width]uint8

	for y := 0; y < Height; y++ {
		if y > 0 {
			expected := syncEnd + int(math.Round(lineSamples))
			syncEnd = sstv.RefineSyncEdge(freqs, expected, searchRadius)
		}

		yStart := float64(syncEnd) + msToSamples(SyncPorchMs, sr)
		yRows[y] = [320]uint8(sstv.SampleChannel(freqs, yStart, yPixelSamples, Width))

		cStart := yStart + msToSamples(YMs+SepMs+PorchMs, sr)
		chroma := sstv.SampleChannel(freqs, cStart, cPixelSamples, Width)

		if y%2 == 0 {
			crRows[y] = [320]uint8(chroma)
		} else {
			cbRows[y] = [320]uint8(chroma)
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	for y := 0; y < Height; y++ {
		evenY := y - (y % 2)
		oddY := min(evenY+1, Height-1)

		for x := 0; x < Width; x++ {
			r, g, b := color.YCbCrToRGB(yRows[y][x], cbRows[oddY][x], crRows[evenY][x])
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}

	}

	return imgutil.SavePNG(outputPath, img)
}
func msToSamples(ms, sr float64) float64 {
	return (ms / 1000.0) * sr
}
