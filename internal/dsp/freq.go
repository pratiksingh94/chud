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

	// dont ask me how this part works, i did NOT do this black magic
	fLow := 1200.0 + centerFreq
	fHigh := 2300.0 + centerFreq
	var wins [4]int
	sumOffsets := 0
	for k := 0; k < 4; k++ {
		f := fLow + (fHigh-fLow)*float64(k)/3.0
		w := int(math.Round(sr / f))
		if w < 1 {
			w = 1
		}
		wins[k] = w
		sumOffsets += w - 1
	}
	if sumOffsets%2 != 0 {
		wins[1]++
		sumOffsets++
	}
	delay := sumOffsets / 2

	filtI := rawI
	filtQ := rawQ
	for _, w := range wins {
		filtI = movingAverage(filtI, w)
		filtQ = movingAverage(filtQ, w)
	}
	if delay > 0 && delay < n {
		for i := 0; i < n; i++ {
			src := i + delay
			if src >= n {
				src = n - 1
			}
			filtI[i] = filtI[src]
			filtQ[i] = filtQ[src]
		}
	}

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

// something worse
// func biquadLPF(in []float64, cutoffHz, sampleRate float64) []float64 {
// 	out := make([]float64, len(in))
// 	if len(in) == 0 {
// 		return out
// 	}

// 	omega := 2.0 * math.Pi * cutoffHz / sampleRate
// 	sn, cs := math.Sin(omega), math.Cos(omega)
// 	alpha := sn / math.Sqrt2

// 	a0 := 1.0 + alpha
// 	b0 := ((1.0 - cs) / 2.0) / a0

// 	b1 := (1.0 - cs) / a0
// 	b2 := b0

// 	a1 := (-2.0 * cs) / a0
// 	a2 := (1.0 - alpha) / a0

// 	var x1, x2, y1, y2 float64

// 	for i, x0 := range in {
// 		y0 := b0*x0 + b1*x1 + b2*x2 - a1*y1 - a2*y2
// 		out[i] = y0

// 		x2, x1 = x1, x0
// 		y2, y1 = y1, y0
// 	}

// 	return out
// }
