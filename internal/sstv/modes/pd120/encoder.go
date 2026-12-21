package pd120

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/imgutil"
	"github.com/pratiksingh94/chud/internal/sstv"
	"image"
	"image/color"
)

func (m Mode) Encode(inputPath, outputPath string) ([]int16, int, error) {
	img, err := imgutil.LoadAndResize(inputPath, Width, Height)
	if err != nil {
		return nil, SampleRate, err
	}

	gen := dsp.NewToneGenerator(SampleRate)

	samples := make([]int16, 0, SampleRate*m.estimatedDurationSec)
	samples = sstv.EncodeVIS(gen, m.vis, samples)

	for pair := 0; pair < LinePair; pair++ {
		y0 := pair * 2
		y1 := y0 + 1
		samples = encodePair(gen, img, y0, y1, samples)
	}

	return samples, SampleRate, nil
}

func encodePair(gen *dsp.ToneGenerator, img image.Image, y0, y1 int, samples []int16) []int16 {
	samples = gen.GenerateTone(SyncFreq, SyncMs, samples)
	samples = gen.GenerateTone(PorchFreq, PorchMs, samples)

	var y0Row, y1Row, crRow, cbRow [Width]uint8

	for x := 0; x < Width; x++ {
		r0, g0, b0, _ := img.At(x, y0).RGBA()
		yy0, cb0, cr0 := color.RGBToYCbCr(uint8(r0>>8), uint8(g0>>8), uint8(b0>>8))

		r1, g1, b1, _ := img.At(x, y1).RGBA()
		yy1, cb1, cr1 := color.RGBToYCbCr(uint8(r1>>8), uint8(g1>>8), uint8(b1>>8))

		y0Row[x] = yy0
		y1Row[x] = yy1

		crRow[x] = uint8((int(cr0) + int(cr1)) / 2)
		cbRow[x] = uint8((int(cb0) + int(cb1)) / 2)
	}

	// two lumincance pass on ts
	samples = encodeRow(gen, &y0Row, samples)
	samples = encodeRow(gen, &crRow, samples)
	samples = encodeRow(gen, &cbRow, samples)
	samples = encodeRow(gen, &y1Row, samples)

	return samples
}

func encodeRow(gen *dsp.ToneGenerator, row *[Width]uint8, samples []int16) []int16 {
	for x := 0; x < Width; x++ {
		freq := BlackFreq + (float64(row[x])/255.0)*FreqRange
		samples = gen.GenerateTone(freq, PixelMs, samples)
	}

	return samples
}
