package sstv

import (
	"fmt"
	"math"
)

func FindFirstLineSyncEnd(freqs []float64, sr float64) (int, error) {
	if _, visEnd, err := DecodeVIS(freqs, sr); err == nil {
		return FindFirstLineSyncEndAfterVIS(freqs, sr, visEnd)
	}

	return findSyncEdgeFrom(freqs, 0, int(0.025*sr))
}

func FindFirstLineSyncEndAfterVIS(freqs []float64, sr float64, visEnd int) (int, error) {
	searchStart := max(0, visEnd-int(0.015*sr))
	return findSyncEdgeFrom(freqs, searchStart, int(0.008*sr))
}

func findSyncEdgeFrom(freqs []float64, startIdx, win int) (int, error) {
	if win < 1 {
		win = 1
	}
	if len(freqs) <= startIdx+win {
		return 0, fmt.Errorf("audio too short (%d samples)", len(freqs))
	}

	inBand := 0
	for i := startIdx; i < startIdx+win; i++ {
		if freqs[i] >= 1050 && freqs[i] <= 1320 {
			inBand++
		}
	}

	armed := false
	for i := startIdx + win; i < len(freqs); i++ {
		if freqs[i] >= 1050 && freqs[i] <= 1320 {
			inBand++
		}
		if freqs[i-win] >= 1050 && freqs[i-win] <= 1320 {
			inBand--
		}

		if float64(inBand)/float64(win) >= 0.75 {
			armed = true
		}

		if armed && freqs[i] > 1350 {
			return i, nil
		}
	}

	return 0, fmt.Errorf("could not find VIS stop / line 0 sync edge (len=%d)", len(freqs))
}

func RefineSyncEdge(freqs []float64, expectedIdx, radius int) int {
	start := max(1, expectedIdx-radius)
	end := min(len(freqs)-1, expectedIdx+radius)

	for i := start; i <= end; i++ {
		if freqs[i-1] <= 1350 && freqs[i] > 1350 {
			return i
		}
	}

	return expectedIdx
}

func SampleChannel(freqs []float64, startSample, pixelWidth float64, width int) []uint8 {
	row := make([]uint8, width)
	n := len(freqs)

	for x := 0; x < width; x++ {
		pStart := startSample + float64(x)*pixelWidth
		pEnd := pStart + pixelWidth

		trim := pixelWidth * 0.2
		i0 := ClampInt(int(math.Round(pStart+trim)), 0, n-1)
		i1 := ClampInt(int(math.Round(pEnd-trim)), i0+1, n)

		var sum float64
		for i := i0; i < i1; i++ {
			sum += freqs[i]
		}

		avgFreq := sum / float64(i1-i0)

		val := ((avgFreq - 1500.0) / 800.0) * 255.0
		row[x] = uint8(ClampInt(int(math.Round(val)), 0, 255))
	}

	return row
}

func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}

	return v
}
