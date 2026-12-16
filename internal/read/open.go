package read

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"io"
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

	orientation := readExifOrientation(file)
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	img, format, err := image.Decode(file)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error Decoding   the image file  : %v", err)
		return nil, err
	}

	if format == "jpeg" && orientation > 1 {
		img = applyOrientation(img, orientation)
	}

	return &Imagedata{
		img,
		format,
	}, nil
}

func readExifOrientation(r io.Reader) int {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil || hdr[0] != 0xFF || hdr[1] != 0xD8 {
		return 1
	}

	var b [1]byte
	for {
		for {
			if _, err := io.ReadFull(r, b[:]); err != nil {
				return 1
			}
			if b[0] == 0xFF {
				break
			}
		}
		for b[0] == 0xFF {
			if _, err := io.ReadFull(r, b[:]); err != nil {
				return 1
			}
		}
		marker := b[0]
		if marker == 0xD9 || marker == 0xDA {
			return 1
		}
		if (marker >= 0xD0 && marker <= 0xD7) || marker == 0x01 {
			continue
		}

		var lenBuf [2]byte
		if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(lenBuf[:])) - 2
		if segLen <= 0 {
			return 1
		}

		if marker == 0xE1 {
			payload := make([]byte, segLen)
			if _, err := io.ReadFull(r, payload); err != nil {
				return 1
			}
			if len(payload) >= 14 && bytes.Equal(payload[:6], []byte("Exif\x00\x00")) {
				return parseTiffOrientation(payload[6:])
			}
			continue
		}

		if seeker, ok := r.(io.Seeker); ok {
			if _, err := seeker.Seek(int64(segLen), io.SeekCurrent); err != nil {
				return 1
			}
		} else if _, err := io.CopyN(io.Discard, r, int64(segLen)); err != nil {
			return 1
		}
	}
}

func parseTiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return 1
	}
	ifdOff := int(order.Uint32(tiff[4:8]))
	if ifdOff < 8 || ifdOff+2 > len(tiff) {
		return 1
	}
	count := int(order.Uint16(tiff[ifdOff : ifdOff+2]))
	for i := 0; i < count; i++ {
		off := ifdOff + 2 + i*12
		if off+12 > len(tiff) {
			break
		}
		if order.Uint16(tiff[off:off+2]) == 0x0112 {
			return int(order.Uint16(tiff[off+8 : off+10]))
		}
	}
	return 1
}

func applyOrientation(img image.Image, orientation int) image.Image {
	if orientation < 2 || orientation > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	src := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(src, src.Bounds(), img, b.Min, draw.Src)

	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch orientation {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			si := src.PixOffset(x, y)
			di := dst.PixOffset(dx, dy)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
	return dst
}
func PrintImageInfo(imageData *Imagedata) {
	bounds := imageData.Img.Bounds()
	fmt.Println("\n--- Image Successfully read ---")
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
