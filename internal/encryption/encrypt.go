package encryption

import (
	"Pixseal/internal/binaryCodes"
	"Pixseal/internal/buffer"
	"Pixseal/internal/croptox"
	"Pixseal/internal/header"
	"Pixseal/internal/read"
	"Pixseal/internal/selection"
	"Pixseal/internal/signature"
	"fmt"
	"os"
)

func Encrypt(imageurl string, password string, data string, outputdir string) error {
	fmt.Println("Initialing...")
	Imagedata, err := read.OpenImage(imageurl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening image: %v\n", err)
		return err
	}

	salt, err := croptox.GenerateSalts()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error generating salts")
		return err
	}
	fmt.Println("Computing...")
	keys, err := croptox.DeriveKeys(password, salt, uint32(Imagedata.Img.Bounds().Dx()), uint32(Imagedata.Img.Bounds().Dy()))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error  Computing and validating keys")
		return err
	}
	pixelarray := buffer.GetPixelArray(Imagedata.Img)

	imagePixelData, err := selection.Selector(pixelarray, keys.KShuffle)
	if err != nil {
		return err
	}
	fmt.Printf("Approximately %d characters can be stored in this image\n", len(imagePixelData.DataPixelIndicesRGB)/56)
	nonce, ciphertext, err := croptox.Encrypt([]byte(data), keys.KEncrypt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encrypting image: %v\n", err)
		return err
	}

	binaryData := binaryCodes.BytesToBits(ciphertext)

	err = binaryCodes.Encodedata(imagePixelData.DataPixelIndicesRGB, binaryData, pixelarray)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding pixel array %v\n", err)
		return err
	}
	headerdata := header.NewHeader(salt, nonce, uint32(len(ciphertext)))
	err = header.WriteHeader(headerdata, imagePixelData.HeaderIndices, pixelarray)
	if err != nil {
		return err
	}
	err = signature.Sign(keys.KMac, pixelarray, imagePixelData.HeaderIndices, uint32(Imagedata.Img.Bounds().Dx()), uint32(Imagedata.Img.Bounds().Dy()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error  Computing and validating signature %v \n", err)
		return err
	}
	fmt.Fprintln(os.Stdout, "Successfully encrypted Data")

	outPath := "./out/image.png"
	if outputdir != "" {
		outPath = outputdir
	}
	if err := buffer.SavePNG(outPath, buffer.CreateImagefrompixels(pixelarray, Imagedata.Img.Bounds())); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "Successfully saved PNG at : %s\n", outPath)
	return nil
}
