package imgutil

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
)

func LoadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening image: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("error opening image: %w", err)
	}

	return img, nil
}

func LoadAndResize(path string, targetW, targetH int) (*image.RGBA, error) {
	img, err := LoadImage(path)
	if err != nil {
		return nil, err
	}

	return ResizeNearestNeighbor(img, targetW, targetH), nil
}

func ResizeNearestNeighbor(src image.Image, targetW, targetH int) *image.RGBA {
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))

	for y := 0; y < targetH; y++ {
		srcY := srcBounds.Min.Y + (y * srcH / targetH)
		for x := 0; x < targetW; x++ {
			srcX := srcBounds.Min.X + (x * srcW / targetW)
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}

	return dst
}

func SavePNG(path string, img image.Image) error {
	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, img)
}
