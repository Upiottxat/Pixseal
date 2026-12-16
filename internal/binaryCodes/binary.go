package binaryCodes

import (
	"errors"
)

func BytesToBits(data []byte) []uint8 {
	bits := make([]uint8, len(data)*8)

	for i, b := range data {
		for j := 7; j >= 0; j-- {
			bits[i*8+(7-j)] = (b >> j) & 1
		}
	}

	return bits
}

func BitsToBytes(bits []uint8) ([]byte, error) {
	if len(bits)%8 != 0 {
		return nil, errors.New("bit length is not a multiple of 8")
	}

	data := make([]byte, len(bits)/8)

	for i := range data {
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | bits[i*8+j]
		}
		data[i] = b
	}

	return data, nil
}

func Encodedata(PixelRGB_Indices []uint32, binaryData []uint8, pixelarray []uint8) error {
	for i, bit := range binaryData {
		if i >= len(PixelRGB_Indices) {
			return errors.New("data is too huge to fit into this image")
		}

		index := PixelRGB_Indices[i]

		if bit == 0 && pixelarray[index]%2 != 0 {
			pixelarray[index]--
		}

		if bit == 1 && pixelarray[index]%2 == 0 {
			pixelarray[index]++
		}
	}
	return nil
}

func DecodeBits(indices []uint32, pixelarray []uint8) []uint8 {
	bits := make([]uint8, len(indices))
	for i, idx := range indices {
		bits[i] = pixelarray[idx] & 1
	}
	return bits
}
