package header

import (
	"Pixseal/internal/binaryCodes"
	"Pixseal/internal/version"
	"encoding/binary"
)

type Header struct {
	version []uint8 //48bits or 6 character 1.0.0
	salt    []uint8 //32bytes or 256 bits
	nonce   []uint8 //12bytes or 96 bits
	dataLen []uint8 //4bytes or 32 bits
}

func NewHeader(salt []byte, nonce []byte, dataLen uint32) *Header {
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, dataLen)
	return &Header{
		version: binaryCodes.BytesToBits([]byte(version.Version)),
		salt:    binaryCodes.BytesToBits(salt),
		nonce:   binaryCodes.BytesToBits(nonce),
		dataLen: binaryCodes.BytesToBits(lenBuf),
	}
}

func WriteHeader(header *Header, headerIndices []uint32, pixelarray []uint8) error {

	if err := binaryCodes.Encodedata(headerIndices[256:304], header.version, pixelarray); err != nil {
		return err
	}

	if err := binaryCodes.Encodedata(headerIndices[304:560], header.salt, pixelarray); err != nil {
		return err
	}

	if err := binaryCodes.Encodedata(headerIndices[560:656], header.nonce, pixelarray); err != nil {
		return err
	}

	if err := binaryCodes.Encodedata(headerIndices[656:688], header.dataLen, pixelarray); err != nil {
		return err
	}

	return nil
}

func ReadHeader(headerIndices []uint32, pixelarray []uint8) (salt []byte, nonce []byte, dataLen uint32, err error) {
	salt, err = binaryCodes.BitsToBytes(binaryCodes.DecodeBits(headerIndices[304:560], pixelarray))
	if err != nil {
		return nil, nil, 0, err
	}
	nonce, err = binaryCodes.BitsToBytes(binaryCodes.DecodeBits(headerIndices[560:656], pixelarray))
	if err != nil {
		return nil, nil, 0, err
	}
	lenBytes, err := binaryCodes.BitsToBytes(binaryCodes.DecodeBits(headerIndices[656:688], pixelarray))
	if err != nil {
		return nil, nil, 0, err
	}
	return salt, nonce, binary.BigEndian.Uint32(lenBytes), nil
}
