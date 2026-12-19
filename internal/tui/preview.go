package tui

import (
	"fmt"
	"image"
	"strings"
)

func RenderPreview(img image.Image, maxW, maxH int) string {
	if img == nil || maxW < 4 || maxH < 2 {
		return ""
	}

	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW == 0 || srcH == 0 {
		return ""
	}

	targetW := maxW
	targetH := maxH * 2

	if float64(srcW)/float64(srcH) > float64(targetW)/float64(targetH) {
		targetH = int(float64(targetW) * float64(srcH) / float64(srcW))
	} else {
		targetW = int(float64(targetH) * float64(srcW) / float64(srcH))
	}

	if targetH%2 != 0 {
		targetH--
	}

	if targetW < 2 || targetH < 2 {
		return ""
	}

	var out strings.Builder
	for y := 0; y < targetH; y += 2 {
		sy0 := b.Min.Y + y*srcH/targetH
		sy1 := b.Min.Y + (y+1)*srcH/targetH

		for x := 0; x < targetW; x++ {
			sx := b.Min.X + x*srcW/targetW
			r1, g1, b1, _ := img.At(sx, sy0).RGBA()
			r2, g2, b2, _ := img.At(sx, sy1).RGBA()

			fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				r1>>8, g1>>8, b1>>8, r2>>8, g2>>8, b2>>8)
		}

		out.WriteString("\x1b[0m\n")
	}

	return out.String()
}
