package Read

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

type Imagedata struct {
	Img    image.Image
	Format string
}

func OpenImage(imagePath string) (*Imagedata, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening the image file : %v", err)
		return nil, err
	}
	defer file.Close()

	img, format, err := image.Decode(file)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error Decoding   the image file  : %v", err)
		return nil, err
	}

	return &Imagedata{
		img,
		format,
	}, nil
}
func PrintImageInfo(imageData *Imagedata) {
	bounds := imageData.Img.Bounds()
	fmt.Println("\n--- Image Successfully Read ---")
	fmt.Printf("Format:      %s\n", strings.ToUpper(imageData.Format))
	fmt.Printf("Dimensions:  %d x %d pixels\n", bounds.Dx(), bounds.Dy())
	fmt.Printf("Color Model: %T\n", imageData.Img)
	fmt.Println("-------------------------------")
}
func PrintPixels(img image.Image) {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()

			// Convert from uint32 range [0,65535] to uint8 range [0,255]
			fmt.Printf(
				"Pixel (%d,%d): R=%d G=%d B=%d A=%d\n",
				x, y,
				uint8(r>>8),
				uint8(g>>8),
				uint8(b>>8),
				uint8(a>>8),
			)
		}
	}

}
