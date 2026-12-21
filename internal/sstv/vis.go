package sstv

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"fmt"
	"math"
	"math/bits"
)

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

func DecodeVIS(freqs []float64, sr float64) (uint8, int, error) {
	startBitIdx, err := findVISStartBit(freqs, sr)
	if err != nil {
		return 0, 0, err
	}

	bitSamples := 0.030 * sr
	cursor := float64(startBitIdx) + bitSamples

	var vis uint8
	for bit := 0; bit < 7; bit++ {
		avg := avgWindow(freqs, cursor, bitSamples)
		if avg < 1200.0 {
			vis |= 1 << bit
		}

		cursor += bitSamples
	}

	parityAvg := avgWindow(freqs, cursor, bitSamples)
	var parityBit int
	if parityAvg < 1200.0 {
		parityBit = 1
	}

	if (bits.OnesCount8(vis)+parityBit)%2 != 0 {
		return 0, 0, fmt.Errorf("VIS parity mismatch for code %d", vis)
	}

	cursor += bitSamples
	return vis, int(math.Round(cursor)), nil
}

func findVISStartBit(freqs []float64, sr float64) (int, error) {
	leaderWin := int(0.150 * sr)
	if len(freqs) <= leaderWin {
		return 0, fmt.Errorf("audio too short for VIS header")
	}

	inLeader := 0
	for i := 0; i < leaderWin; i++ {
		if freqs[i] >= 1750 && freqs[i] <= 2050 {
			inLeader++
		}
	}

	sawLeader := false
	for i := leaderWin; i < len(freqs); i++ {
		if freqs[i] >= 1750 && freqs[i] <= 2050 {
			inLeader++
		}

		if freqs[i-leaderWin] >= 1750 && freqs[i-leaderWin] <= 2050 {
			inLeader--

		}

		if float64(inLeader)/float64(leaderWin) >= 0.80 {
			sawLeader = true
		}

		if sawLeader && freqs[i] < 1350 {
			if isSustainedLow(freqs, i, int(0.022*sr)) {
				return i, nil
			}

			sawLeader = false
		}
	}

	return 0, fmt.Errorf("could not find VIS start bit")
}

func isSustainedLow(freqs []float64, start, length int) bool {
	end := start + length
	if end > len(freqs) {
		return false
	}

	hits := 0
	for i := start; i < end; i++ {
		if freqs[i] >= 1050 && freqs[i] <= 1350 {
			hits++
		}
	}

	return float64(hits)/float64(length) >= 0.80
}

func avgWindow(freqs []float64, start, width float64) float64 {
	trim := width * 0.2
	i0 := ClampInt(int(math.Round(start+trim)), 0, len(freqs)-1)
	i1 := ClampInt(int(math.Round(start+width-trim)), i0+1, len(freqs))

	var sum float64
	for i := i0; i < i1; i++ {
		sum += freqs[i]
	}

	return sum / float64(i1-i0)
}
