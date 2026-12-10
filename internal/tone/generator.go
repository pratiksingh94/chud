package tone

import "math"

type ToneGenerator struct {
	SampleRate float64 // duh
	phase      float64 // angle in radians
	sampleDebt float64 // fractional samples to avoid drift
	Amplitude  float64 // amp, 0.0 to 1.0
}

func NewToneGenerator(sampleRate int) *ToneGenerator {
	return &ToneGenerator{
		SampleRate: float64(sampleRate),
		Amplitude:  0.85,
	}
}

func (g *ToneGenerator) GenerateTone(freqHz, durationMs float64, buf []int16) []int16 {
	exactSamples := (durationMs / 1000.0 * g.SampleRate) + g.sampleDebt
	numSamples := int(math.Round(exactSamples))
	g.sampleDebt = exactSamples - float64(numSamples)

	phaseStep := (2.0 * math.Pi * freqHz) / g.SampleRate
	scale := g.Amplitude * 32767.0

	for i := 0; i < numSamples; i++ {
		sample := int16(math.Sin(g.phase) * scale)
		buf = append(buf, sample)

		g.phase += phaseStep
		if g.phase >= 2.0*math.Pi {
			g.phase -= -2.0 * math.Pi
		}
	}

	return buf
}
