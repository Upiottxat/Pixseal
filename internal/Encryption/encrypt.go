package Encryption

import (
	"Pixseal/internal/Read"
	"Pixseal/internal/croptox"
	"fmt"
	"os"
)

func Encrypt(imageurl string, password string, outputdir string) error {
	Imagedata, err := Read.OpenImage(imageurl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening image: %v\n", err)
		return err
	}

	salt, err := croptox.GenerateSalts()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error generating salts")
		return err
	}
	keys, err := croptox.DeriveKeys(password, salt, uint32(Imagedata.Img.Bounds().Dx()), uint32(Imagedata.Img.Bounds().Dy()))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error  Computing and validating keys")
		return err
	}
	
	return nil
}
