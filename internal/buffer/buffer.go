package buffer

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

func ToNRGBA(img image.Image) *image.NRGBA {
	bounds := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, bounds, img, bounds.Min, draw.Src)
	return dst
}
func CreateImagefrompixels(pixels []uint8, bounds image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(bounds)
	copy(img.Pix, pixels)
	return img
}
func SavePNG(outpath string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(outpath), 0755); err != nil {
		return err
	}
	f, err := os.Create(outpath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
func GetPixelArray(img image.Image) []uint8 {
	rgba := ToNRGBA(img)
	return rgba.Pix

}
