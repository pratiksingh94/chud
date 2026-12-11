// ugly code alert lmao
// todo: transfer each thing to seperate file

package martinm1

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

func Encode(path *string) {
	img := preprocess(path)

	bounds := img.Bounds()
	fmt.Printf("dimensions: %dx%d\n", bounds.Dx(), bounds.Dy())
}

func preprocess(path *string) image.Image {
	file, err := os.Open(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening image: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening image: %v\n", err)
		os.Exit(1)
	}

	img = resizeNearestNeighbor(img, 320, 256)

	return img

}

func resizeNearestNeighbor(src image.Image, targetW, targetH int) *image.RGBA {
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
