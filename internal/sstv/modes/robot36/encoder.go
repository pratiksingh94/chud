package robot36

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/imgutil"
	"github.com/pratiksingh94/chud/internal/sstv"
	"github.com/pratiksingh94/chud/internal/wav"
	"fmt"
	"image"
	"image/color"
	"os"
)

func (Mode) Encode(inputPath, outputPath string) ([]int16, int, error) {
	img, err := imgutil.LoadAndResize(inputPath, Width, Height)
	if err != nil {
		return nil, SampleRate, err
	}

	gen := dsp.NewToneGenerator(SampleRate)
	samples := make([]int16, 0, SampleRate*EstimatedDuration)

	samples = sstv.EncodeVIS(gen, VISCode, samples)

	for y := 0; y < Height; y++ {
		samples = encodeScanline(gen, img, y, samples)
	}

	return samples, SampleRate, nil
}

func encodeScanline(gen *dsp.ToneGenerator, img image.Image, y int, samples []int16) []int16 {
	samples = gen.GenerateTone(SyncFreq, SyncMs, samples)
	samples = gen.GenerateTone(SyncPorchFreq, SyncPorchMs, samples)

	for x := 0; x < Width; x++ {
		r, g, b, _ := img.At(x, y).RGBA()
		yy, _, _ := color.RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(b>>8))
		samples = gen.GenerateTone(valToFreq(yy), YPixelMs, samples)
	}

	if y%2 == 0 {
		samples = gen.GenerateTone(EvenSepFreq, SepMs, samples)
	} else {
		samples = gen.GenerateTone(OddSepFreq, SepMs, samples)
	}

	samples = gen.GenerateTone(PorchFreq, PorchMs, samples)

	for x := 0; x < Width; x++ {
		r, g, b, _ := img.At(x, y).RGBA()
		_, cb, cr := color.RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(b>>8))
		val := cr
		if y%2 == 1 {
			val = cb
		}

		samples = gen.GenerateTone(valToFreq(val), ChromaPixelMs, samples)
	}

	return samples
}

func valToFreq(val uint8) float64 {
	return BlackFreq + (float64(val)/255.0)*FreqRange
}

func writeWAV(outputPath string, samples []int16) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	return wav.WriteWav(f, samples, SampleRate, 1)
}
