package dsp

import "math"

func EstimateFrequencies(samples []float64, sampleRate int) []float64 {
	n := len(samples)
	freqs := make([]float64, n)

	if n == 0 {
		return freqs
	}

	// cuz it sits right in the middle of 1100-2300 Hz
	const centerFreq = 1750.0

	sr := float64(sampleRate)
	omega := 2.0 * math.Pi * centerFreq / sr

	// bring down to complex baseband I + jQ
	rawI := make([]float64, n)
	rawQ := make([]float64, n)

	for i, s := range samples {
		angle := omega * float64(i)
		rawI[i] = s * math.Cos(angle)
		rawQ[i] = -s * math.Sin(angle)
	}

	// jingle bell jingle bell
	win := int(math.Round(0.00036 * sr))
	if win < 1 {
		win = 1
	}

	filtI := movingAverage(movingAverage(rawI, win), win)
	filtQ := movingAverage(movingAverage(rawQ, win), win)

	// compute freq from phase diff
	hzPerRad := sr / (2.0 * math.Pi)
	for i := 1; i < n; i++ {
		i0, q0 := filtI[i-1], filtQ[i-1]
		i1, q1 := filtI[i], filtQ[i]

		cross := i0*q1 - q0*i1
		dot := i0*i1 + q0*q1

		dPhi := math.Atan2(cross, dot)
		freqs[i] = centerFreq + dPhi*hzPerRad

	}

	freqs[0] = freqs[1]
	return freqs

}

// uhh something
func movingAverage(in []float64, win int) []float64 {
	n := len(in)
	out := make([]float64, n)
	var sum float64

	for i := 0; i < n; i++ {
		sum += in[i]
		if i >= win {
			sum -= in[i-win]
		}

		count := i + 1
		if count > win {
			count = win
		}

		out[i] = sum / float64(count)
	}

	return out
}
