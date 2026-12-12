package martinm1

import (
	"chud/internal/preprocessor"
	"chud/internal/tone"
	"chud/internal/wav"
	"fmt"
	"os"
)

func Encode(inputPath string, outputPath string) {
	img := preprocessor.Preprocess(inputPath, "martin_m1")

	// bounds := img.Bounds()
	// fmt.Printf("dimensions: %dx%d\n", bounds.Dx(), bounds.Dy())

	sampleRate := 44100
	gen := tone.NewToneGenerator(sampleRate)
	var samples []int16

	samples = gen.GenerateTone(1900, 300, samples) // leader tone
	samples = gen.GenerateTone(1200, 10, samples)  // break
	samples = gen.GenerateTone(1900, 300, samples) // leader tone
	samples = gen.GenerateTone(1200, 30, samples)  // VIS start

	// VIS
	// 44 = 0101100
	// lsb-first: 0011010 + 1 parity bit
	// 30 ms each
	// 1 = 1100Hz
	// 0 = 1300Hz

	b1 := 1100.0
	b0 := 1300.0

	samples = gen.GenerateTone(b0, 30, samples)
	samples = gen.GenerateTone(b0, 30, samples)
	samples = gen.GenerateTone(b1, 30, samples)
	samples = gen.GenerateTone(b1, 30, samples)
	samples = gen.GenerateTone(b0, 30, samples)
	samples = gen.GenerateTone(b1, 30, samples)
	samples = gen.GenerateTone(b0, 30, samples)

	samples = gen.GenerateTone(b1, 30, samples)

	samples = gen.GenerateTone(1200, 30, samples) // VIS end

	colorToFreq := func(val uint8) float64 {
		return 1500.0 + (float64(val)/255.0)*800.0
	}

	syncFreq := 1200.0
	porchFreq := 1500.0
	syncMs := 4.862
	porchMs := 0.572
	pixelMs := 146.432 / 320.0 // 0.4576 ms per pixel, yo lowk grey code k-map index ahhh

	if cap(samples) < sampleRate*116 {
		grown := make([]int16, len(samples), sampleRate*116)
		copy(grown, samples)
		samples = grown
	}

	for y := 0; y < 256; y++ {
		// horizontal sync + porch
		samples = gen.GenerateTone(syncFreq, syncMs, samples)
		samples = gen.GenerateTone(porchFreq, porchMs, samples)

		// green channel
		for x := 0; x < 320; x++ {
			_, g, _, _ := img.At(x, y).RGBA()
			samples = gen.GenerateTone(colorToFreq(uint8(g>>8)), pixelMs, samples)
		}
		samples = gen.GenerateTone(porchFreq, porchMs, samples) // seperator

		// blue channel
		for x := 0; x < 320; x++ {
			_, _, b, _ := img.At(x, y).RGBA()
			samples = gen.GenerateTone(colorToFreq(uint8(b>>8)), pixelMs, samples)
		}
		samples = gen.GenerateTone(porchFreq, porchMs, samples) // seperator

		// red channel
		for x := 0; x < 320; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			samples = gen.GenerateTone(colorToFreq(uint8(r>>8)), pixelMs, samples)
		}
		samples = gen.GenerateTone(porchFreq, porchMs, samples) // seperator
	}

	f, err := os.Create(outputPath)
	if err != nil {
		fmt.Printf("failed to create output file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := wav.WriteWav(f, samples, sampleRate, 1); err != nil {
		fmt.Printf("failed to write output file: %v\n", err)
		os.Exit(1)
	}

}
