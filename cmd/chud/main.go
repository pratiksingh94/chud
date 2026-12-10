package main

import (
	"chud/internal/tone"
	"chud/internal/wav"
	"fmt"
	"os"
)

func main() {
	fmt.Println("um hi")

	sampleRate := 44100

	gen := tone.NewToneGenerator(sampleRate)
	var samples []int16

	samples = gen.GenerateTone(1900, 300, samples)
	samples = gen.GenerateTone(1200, 10, samples)
	samples = gen.GenerateTone(1900, 300, samples)
	samples = gen.GenerateTone(2300, 500, samples)

	f, err := os.Create("outout.wav")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := wav.WriteWav(f, samples, sampleRate, 1); err != nil {
		panic(err)
	}
}
