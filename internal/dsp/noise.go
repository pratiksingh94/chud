package dsp

import (
	"math"
	"math/rand"
)

// AWGN is Ay wagwan
// laugh.
func AddAWGN(samples []int16, snrDB float64, seed int64) {
	if len(samples) == 0 {
		return

	}

	var sumSq float64
	for _, s := range samples {
		v := float64(s)
		sumSq += v * v
	}

	signalPower := sumSq / float64(len(samples))
	if signalPower == 0 {
		return
	}

	noisePower := signalPower / math.Pow(10.0, snrDB/10.0)
	noiseStd := math.Sqrt(noisePower)

	rng := rand.New(rand.NewSource(seed))
	for i, s := range samples {
		noisy := float64(s) + rng.NormFloat64()*noiseStd

		if noisy > math.MaxInt16 {
			noisy = math.MaxInt16
		} else if noisy < math.MinInt16 {
			noisy = math.MinInt16
		}

		samples[i] = int16(math.Round(noisy))
	}

}
