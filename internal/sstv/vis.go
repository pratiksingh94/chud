package sstv

import "chud/internal/dsp"

func EncodeVIS(gen *dsp.ToneGenerator, visCode uint8, samples []int16) []int16 {
	samples = gen.GenerateTone(1900, 300, samples) // leader tone
	samples = gen.GenerateTone(1200, 10, samples)  // break
	samples = gen.GenerateTone(1900, 300, samples) // leader tone
	samples = gen.GenerateTone(1200, 30, samples)  // VIS start

	// 7-bit VIS code, lsb-first + 1 parity bit, 30 ms each
	// 1 = 1100Hz, 0 = 1300Hz
	const (
		b1 = 1100.0
		b0 = 1300.0
	)

	ones := 0
	for bit := 0; bit < 7; bit++ {
		if (visCode>>bit)&1 == 1 {
			samples = gen.GenerateTone(b1, 30, samples)
			ones++
		} else {
			samples = gen.GenerateTone(b0, 30, samples)
		}
	}

	if ones%2 != 0 {
		samples = gen.GenerateTone(b1, 30, samples)
	} else {
		samples = gen.GenerateTone(b0, 30, samples)
	}

	samples = gen.GenerateTone(1200, 30, samples) // VIS end
	return samples
}
