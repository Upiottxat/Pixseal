package buffer

import (
	"image"
	"image/draw"
	"image/png"
	"os"
)

func ToNRGBA(img image.Image) *image.NRGBA {
	bounds := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, bounds, img, bounds.Min, draw.Src)
	return dst
}
func savePNG(outpath string, img image.Image) error {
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
