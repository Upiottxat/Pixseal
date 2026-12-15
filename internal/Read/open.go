package Read

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

func OpenImage(imagePath string) (image.Image, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening the image file : %v", err)
		return nil, err
	}
	defer file.Close()

	img, format, err := image.Decode(file)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error Decoding   the image file  : %v", err)
	}
	bounds := img.Bounds()
	fmt.Println("\n--- Image Successfully Read ---")
	fmt.Printf("Format:      %s\n", strings.ToUpper(format))
	fmt.Printf("Dimensions:  %d x %d pixels\n", bounds.Dx(), bounds.Dy())
	fmt.Printf("Color Model: %T\n", img)
	fmt.Println("-------------------------------")
	return img, nil
}
