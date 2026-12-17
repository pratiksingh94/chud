package martin

import (
	"chud/internal/dsp"
	"chud/internal/imgutil"
	"chud/internal/sstv"
	"chud/internal/wav"
	"image"
	"image/color"
	"math"
)

func (M1) Decode(inputPath, outputPath string) error {
	return Decode(inputPath, outputPath)
}

func Decode(inputPath, outputPath string) error {
	w, err := wav.ReadWAV(inputPath)
	if err != nil {
		return err
	}

	samples, err := w.GetSamples()
	if err != nil {
		return err
	}

	sr := float64(w.SampleRate)
	freqs := dsp.EstimateFrequencies(samples, int(w.SampleRate))

	syncEnd, err := sstv.FindFirstLineSyncEnd(freqs, sr)
	if err != nil {
		return err
	}

	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	lineSamples := msToSamples(LineMs, sr)
	searchRadius := int(msToSamples(SyncSearchRadiusMs, sr))

	for y := 0; y < Height; y++ {
		if y > 0 {
			expected := syncEnd + int(math.Round(lineSamples))
			syncEnd = sstv.RefineSyncEdge(freqs, expected, searchRadius)
		}

		decodeScanline(freqs, sr, syncEnd, y, img)
	}

	return imgutil.SavePNG(outputPath, img)
}

func decodeScanline(freqs []float64, sr float64, syncEnd, y int, img *image.RGBA) {
	cursor := float64(syncEnd) + msToSamples(PorchMs, sr)
	pixelSamples := msToSamples(PixelMs, sr)
	chanStep := msToSamples(ChanMs+PorchMs, sr)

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
