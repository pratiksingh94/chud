package dsp

import (
	"math"
	"math/cmplx"
)

func fftInPlace(buf []complex128) {
	n := len(buf)

	// bit reversal permutation
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}

		j ^= bit
		if i < j {
			buf[i], buf[j] = buf[j], buf[i]
		}
	}

	// happy thanksgiving (get it?)
	for size := 2; size <= n; size <<= 1 {
		half := size >> 1
		angle := -2.0 * math.Pi / float64(size)
		wStep := cmplx.Exp(complex(0, angle))

		for start := 0; start < n; start += size {
			w := complex(1, 0)
			for k := 0; k < half; k++ {
				even := buf[start+k]
				odd := w * buf[start+k+half]
				buf[start+k] = even + odd
				buf[start+k+half] = even - odd
				w *= wStep
			}
		}
	}
}

func BandSpectrum(samples []float64, sampleRate int, fftSize int, minHz, maxHz float64, bins int) []float64 {
	out := make([]float64, bins)
	if len(samples) == 0 || sampleRate <= 0 || fftSize < 2 || bins <= 0 {
		return out
	}

	buf := make([]complex128, fftSize)
	copyLen := min(len(samples), fftSize)
	denom := float64(max(1, copyLen-1))

	for i := 0; i < copyLen; i++ {
		// han bolo
		hann := 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/denom))
		buf[i] = complex(samples[i]*hann, 0)
	}

	fftInPlace(buf)

	const mindB = -60.0
	const maxdB = 0.0

	hzPerBin := float64(sampleRate) / float64(fftSize)
	normScale := float64(fftSize) / 4.0

	for b := 0; b < bins; b++ {
		f0 := minHz + (maxHz-minHz)*float64(b)/float64(bins)
		f1 := minHz + (maxHz-minHz)*float64(b+1)/float64(bins)

		k0 := int(math.Floor(f0 / hzPerBin))
		k1 := int(math.Ceil(f1 / hzPerBin))
		k0 = max(0, min(k0, fftSize/2-1))
		k1 = max(k0, min(k1, fftSize/2-1))

		var peak float64
		for k := k0; k <= k1; k++ {
			if mag := cmplx.Abs(buf[k]) / normScale; mag > peak {
				peak = mag
			}
		}

		db := 20.0 * math.Log10(peak+1e-9)
		v := (db - mindB) / (maxdB - mindB)
		if v < 0 {
			v = 0
		} else if v > 1 {
			v = 1
		}
		out[b] = v
	}

	return out
}
