package decoding

import (
	"chud/internal/dsp"
	"chud/internal/wav"
	"fmt"
	"os"
)

func Decode(inputPath, outputPath string) {
	WAV, err := wav.ReadWAV(inputPath)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	samples, err := WAV.GetSamples()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	sampleRate := 44100
	freqs := dsp.EstimateFrequencies(samples, sampleRate)

	n := 10000
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += freqs[i]
	}

	fmt.Println("average feq over 10000 samples: ", sum/float64(n))
	// average feq over 10000 samples:  1898.9858884103771
	// yessir

}
