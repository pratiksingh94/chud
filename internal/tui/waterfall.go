package tui

import (
	"fmt"
	"math"
	"strings"
)

var barBlocks = []rune(" ▁▂▃▄▅▆▇█")

func sampleBin(bins []float64, x, width int) float64 {
	if len(bins) == 0 || width <= 0 {
		return 0
	}

	idx := min(x*len(bins)/width, len(bins)-1)
	return bins[idx]
}

func renderSpectrumBar(bins, peakHold []float64, width int, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	var out strings.Builder
	// for i := 0; i < width; i++ {
	// 	var v float64
	// 	if len(bins) > 0 {
	// 		idx := i * len(bins) / width

	// 		if idx >= len(bins) {
	// 			idx = len(bins) - 1
	// 		}
	// 		v = bins[idx]
	// 	}

	// 	level := int(math.Round(v * float64(len(barBlocks)-1)))
	// 	level = max(0, min(level, len(barBlocks)-1))

	// 	r, g, b := heatColor(v)
	// 	fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm%c", r, g, b, barBlocks[level])
	// }

	for r := height - 1; r >= 0; r-- {
		for x := 0; x < width; x++ {
			v := sampleBin(bins, x, width)
			p := sampleBin(peakHold, x, width)

			filled := v*float64(height) - float64(r)
			peakRow := int(math.Floor(p * float64(height)))

			if peakRow >= height {
				peakRow = height - 1
			}

			switch {
			case filled >= 1.0:
				cr, cg, cb := heatColor(float64(r+1) / float64(height))
				fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm█", cr, cg, cb)
			case filled > 0.0:
				level := int(math.Round(filled * float64(len(barBlocks)-1)))
				level = max(1, min(level, len(barBlocks)-1))
				cr, cg, cb := heatColor(v)
				fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm%c", cr, cg, cb, barBlocks[level])
			case p > 0.02 && r == peakRow:
				cr, cg, cb := heatColor(p)
				fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm─", cr, cg, cb)
			default:
				out.WriteByte(' ')
			}
		}

		out.WriteString("\x1b[0m")
		if r > 0 {
			out.WriteByte('\n')
		}
	}
	// out.WriteString("\x1b[0m")

	return out.String()
}

func renderFreqRuler(minHz, maxHz float64, width int, marks []int) string {
	if width <= 0 {
		return ""
	}

	row := make([]rune, width)
	for i := range row {
		row[i] = ' '
	}

	for _, hz := range marks {
		if float64(hz) < minHz || float64(hz) > maxHz {
			continue
		}

		pos := int(math.Round((float64(hz) - minHz) / (maxHz - minHz) * float64(width-1)))
		label := fmt.Sprintf("%d", hz)
		start := pos - len(label)/2

		if start < 0 {
			start = 0
		}

		if start+len(label) > width {
			start = width - len(label)
		}

		if start >= 0 {
			for i, ch := range label {
				row[start+i] = ch
			}
		}
	}

	return dimStyle.Render(string(row))
}

func renderWaterfall(rows [][]float64, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	var out strings.Builder

	for y := 0; y < height; y++ {
		r0Idx := y * 2
		r1Idx := r0Idx + 1
		for x := 0; x < width; x++ {
			var v0, v1 float64
			if r0Idx < len(rows) && len(rows[r0Idx]) > 0 {
				v0 = rows[r0Idx][min(x*len(rows[r0Idx])/width, len(rows[r0Idx])-1)]
			}

			if r1Idx < len(rows) && len(rows[r1Idx]) > 0 {
				v1 = rows[r1Idx][min(x*len(rows[r1Idx])/width, len(rows[r1Idx])-1)]
			}

			r0, g0, b0 := heatColor(v0)
			r1, g1, b1 := heatColor(v1)

			fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", r0, g0, b0, r1, g1, b1)
		}
		out.WriteString("\x1b[0m")

		if y < height-1 {
			out.WriteByte('\n')
		}
	}

	return out.String()
}

func heatColor(v float64) (uint8, uint8, uint8) {
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}

	type stop struct {
		pos     float64
		r, g, b float64
	}

	stops := []stop{
		{0.00, 8, 8, 24},
		{0.25, 24, 58, 160},
		{0.55, 20, 190, 210},
		{0.80, 245, 220, 60},
		{1.00, 255, 255, 255},
	}

	for i := 0; i < len(stops)-1; i++ {
		a, b := stops[i], stops[i+1]
		if v <= b.pos {
			t := (v - a.pos) / (b.pos - a.pos)
			return uint8(a.r + t*(b.r-a.r)), uint8(a.g + t*(b.g-a.g)), uint8(a.b + t*(b.b-a.b))
		}
	}

	return 255, 255, 255
}
