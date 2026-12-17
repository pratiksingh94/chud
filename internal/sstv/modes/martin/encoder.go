package martin

import (
	"chud/internal/dsp"
	"chud/internal/imgutil"
	"chud/internal/sstv"
	"chud/internal/wav"
	"fmt"
	"image"
	"image/color"
	"os"
)

type colorChannel int

const (
	channelGreen colorChannel = iota
	channelBlue
	channelRed
)

func (M1) Encode(inputPath, outputPath string) error {
	return Encode(inputPath, outputPath)
}

func Encode(inputPath, outputPath string) error {
	img, err := imgutil.LoadAndResize(inputPath, Width, Height)
	if err != nil {
		return err
	}

	gen := dsp.NewToneGenerator(SampleRate)
	var samples []int16

	samples = sstv.EncodeVIS(gen, VISCode, samples)

	if cap(samples) < SampleRate*EstimatedDurationSec {
		grown := make([]int16, len(samples), SampleRate*EstimatedDurationSec)
		copy(grown, samples)
		samples = grown
	}

	for y := 0; y < Height; y++ {
		samples = encodeScanline(gen, img, y, samples)
	}

	return writeWAV(outputPath, samples)
}

func encodeScanline(gen *dsp.ToneGenerator, img image.Image, y int, samples []int16) []int16 {
	// horizontal sync + porch
	samples = gen.GenerateTone(SyncFreq, SyncMs, samples)
	samples = gen.GenerateTone(PorchFreq, PorchMs, samples)

	// green channel
	samples = encodeChannel(gen, img, y, channelGreen, samples)
	samples = gen.GenerateTone(PorchFreq, PorchMs, samples) // seperator

	// blue channel
	samples = encodeChannel(gen, img, y, channelBlue, samples)
	samples = gen.GenerateTone(PorchFreq, PorchMs, samples) // seperator

	// red channel
	samples = encodeChannel(gen, img, y, channelRed, samples)
	samples = gen.GenerateTone(PorchFreq, PorchMs, samples) // seperator

	return samples
}

func encodeChannel(gen *dsp.ToneGenerator, img image.Image, y int, ch colorChannel, samples []int16) []int16 {
	for x := 0; x < Width; x++ {
		val := channelValue(img.At(x, y), ch)
		samples = gen.GenerateTone(colorToFreq(val), PixelMs, samples)
	}
	return samples
}

func channelValue(c color.Color, ch colorChannel) uint8 {
	r, g, b, _ := c.RGBA()
	switch ch {
	case channelGreen:
		return uint8(g >> 8)
	case channelBlue:
		return uint8(b >> 8)
	case channelRed:
		return uint8(r >> 8)
	default:
		return 0
	}
}

func colorToFreq(val uint8) float64 {
	return BlackFreq + (float64(val)/255.0)*FreqRange
}

func writeWAV(outputPath string, samples []int16) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	if err := wav.WriteWav(f, samples, SampleRate, 1); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}
