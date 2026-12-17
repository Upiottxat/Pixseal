package encryption

import (
	"Pixseal/internal/binaryCodes"
	"Pixseal/internal/buffer"
	"Pixseal/internal/croptox"
	"Pixseal/internal/header"
	"Pixseal/internal/read"
	"Pixseal/internal/selection"
	"Pixseal/internal/signature"
	"Pixseal/internal/version"
	"errors"
	"fmt"
)

func Decrypt(imageurl string, password string) (string, error) {
	imagedata, err := read.OpenImage(imageurl)
	if err != nil {
		return "", err
	}

	width := uint32(imagedata.Img.Bounds().Dx())
	height := uint32(imagedata.Img.Bounds().Dy())
	pixelarray := buffer.GetPixelArray(imagedata.Img)

	headerIndices, err := selection.HeaderRGBIndices(pixelarray)
	if err != nil {
		return "", err
	}

	ver, salt, nonce, dataLen, err := header.ReadHeader(headerIndices, pixelarray)
	if err != nil {
		return "", err
	}
	if ver != version.Version {
		return "", fmt.Errorf("unsupported or invalid Pixseal version: %q", ver)
	}

	keys, err := croptox.DeriveKeys(password, salt, width, height)
	if err != nil {
		return "", err
	}

	ok, err := signature.Verify(keys.KMac, pixelarray, headerIndices, width, height)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("decryption failed: invalid password or corrupted image")
	}

	imagePixelData, err := selection.Selector(pixelarray, keys.KShuffle)
	if err != nil {
		return "", err
	}

	bitCount := int(dataLen) * 8
	if bitCount == 0 || bitCount > len(imagePixelData.DataPixelIndicesRGB) {
		return "", errors.New("decryption failed: invalid payload length in header")
	}

	cipherBits := binaryCodes.DecodeBits(imagePixelData.DataPixelIndicesRGB[:bitCount], pixelarray)
	ciphertext, err := binaryCodes.BitsToBytes(cipherBits)
	if err != nil {
		return "", err
	}

	plaintext, err := croptox.Decrypt(nonce, ciphertext, keys.KEncrypt)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
