package martinm1

import (
	"chud/internal/dsp"
	"chud/internal/wav"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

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

	syncEnd, err := findFirstLineSyncEnd(freqs, sr)
	if err != nil {
		return err
	}

	syncMs := 4.862
	porchMs := 0.572
	chanMs := 146.432
	pixelMs := chanMs / 320.0
	lineMs := syncMs + porchMs + 3*(chanMs+porchMs) // close enough?

	msToSamples := func(ms float64) float64 {
		return (ms / 1000.0) * sr
	}

	img := image.NewRGBA(image.Rect(0, 0, 320, 256))
	lineSamples := msToSamples(lineMs)
	searchRadius := int(msToSamples(3.0))

	for y := 0; y < 256; y++ {
		if y > 0 {
			expected := syncEnd + int(math.Round(lineSamples))
			syncEnd = refineSyncEdge(freqs, expected, searchRadius)
		}

		cursor := float64(syncEnd) + msToSamples(porchMs)

		gRow := sampleChannel(freqs, cursor, msToSamples(pixelMs))
		cursor += msToSamples(chanMs + porchMs)

		bRow := sampleChannel(freqs, cursor, msToSamples(pixelMs))
		cursor += msToSamples(chanMs + porchMs)

		rRow := sampleChannel(freqs, cursor, msToSamples(pixelMs))
		// cursor += msToSamples(chanMs + porchMs)

		for x := 0; x < 320; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: rRow[x],
				G: gRow[x],
				B: bRow[x],
				A: 255,
			})
		}

	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, img)

}

func findFirstLineSyncEnd(freqs []float64, sr float64) (int, error) {
	// fmt.Println(freqs[26000])
	// fmt.Println(freqs[35000])
	win := int(0.025 * sr)
	if len(freqs) <= win {
		return 0, fmt.Errorf("audio too short (%d samples)", len(freqs))
	}

	inBand := 0
	for i := 0; i < win; i++ {
		if freqs[i] >= 1100 && freqs[i] <= 1280 {
			inBand++
		}
	}

	armed := false
	for i := win; i < len(freqs); i++ {
		if freqs[i] >= 1050 && freqs[i] <= 1320 {
			inBand++
		}
		if freqs[i-win] >= 1100 && freqs[i-win] <= 1280 {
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

func refineSyncEdge(freqs []float64, expectedIdx, radius int) int {
	start := max(1, expectedIdx-radius)
	end := min(len(freqs)-1, expectedIdx+radius)

	for i := start; i <= end; i++ {
		if freqs[i-1] <= 1350 && freqs[i] > 1350 {
			return i
		}
	}

	return expectedIdx
}

func sampleChannel(freqs []float64, startSample, pixelWidth float64) [320]uint8 {
	var row [320]uint8
	n := len(freqs)

	for x := 0; x < 320; x++ {
		pStart := startSample + float64(x)*pixelWidth
		pEnd := pStart + pixelWidth

		trim := pixelWidth * 0.2
		i0 := clampInt(int(math.Round(pStart+trim)), 0, n-1)
		i1 := clampInt(int(math.Round(pEnd-trim)), i0+1, n)

		var sum float64
		for i := i0; i < i1; i++ {
			sum += freqs[i]
		}

		avgFreq := sum / float64(i1-i0)

		val := ((avgFreq - 1500.0) / 800.0) * 255.0
		row[x] = uint8(clampInt(int(math.Round(val)), 0, 255))
	}

	return row
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}

	return v
}
