package pd120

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
	pairSamples := msToSamples(PairsMs, sr)
	chanSamples := msToSamples(ChanMs, sr)
	pixelSamples := msToSamples(PixelMs, sr)
	searchRadius := int(msToSamples(SyncSearchRadius, sr))

	for pair := 0; pair < LinePair; pair++ {
		if pair > 0 {
			expected := syncEnd + int(math.Round(pairSamples))
			syncEnd = sstv.RefineSyncEdge(freqs, expected, searchRadius)
		}

		cursor := float64(syncEnd) + msToSamples(PorchMs, sr)
		y0Row := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)
		cursor += chanSamples

		crRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)
		cursor += chanSamples

		cbRow := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)
		cursor += chanSamples

		y1Row := sstv.SampleChannel(freqs, cursor, pixelSamples, Width)

		y0 := pair * 2
		y1 := y0 + 1
		for x := 0; x < Width; x++ {
			r0, g0, b0 := color.YCbCrToRGB(y0Row[x], cbRow[x], crRow[x])
			img.SetRGBA(x, y0, color.RGBA{R: r0, G: g0, B: b0, A: 255})

			r1, g1, b1 := color.YCbCrToRGB(y1Row[x], cbRow[x], crRow[x])
			img.SetRGBA(x, y1, color.RGBA{R: r1, G: g1, B: b1, A: 255})
		}
	}

	return imgutil.SavePNG(outputPath, img)
}

func msToSamples(ms, sr float64) float64 {
	return (ms / 1000.0) * sr
}
