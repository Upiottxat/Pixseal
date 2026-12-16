package signature

import (
	"Pixseal/internal/binaryCodes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
)

func Sign(kMac []byte, pixelarray []uint8, HeaderIndices []uint32, width, height uint32) error {
	MAC := generateMAC(kMac, pixelarray, HeaderIndices[:256], width, height)
	err := binaryCodes.Encodedata(HeaderIndices[:256], binaryCodes.BytesToBits(MAC), pixelarray)
	if err != nil {
		return err
	}
	return nil
}

func Verify(kMac []byte, pixelarray []uint8, HeaderIndices []uint32, width, height uint32) (bool, error) {
	storedMAC, err := binaryCodes.BitsToBytes(binaryCodes.DecodeBits(HeaderIndices[:256], pixelarray))
	if err != nil {
		return false, err
	}
	return verifyMAC(kMac, pixelarray, HeaderIndices[:256], width, height, storedMAC), nil
}

func generateMAC(kMac []byte, pixelarray []uint8, signatureIndices []uint32, width, height uint32) []byte {
	h := hmac.New(sha256.New, kMac)

	widthBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(widthBytes, width)
	h.Write(widthBytes)

	heightBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(heightBytes, height)
	h.Write(heightBytes)

	skipMap := make(map[uint32]bool, len(signatureIndices))
	for _, idx := range signatureIndices {
		skipMap[idx] = true
	}

	for i := uint32(0); i < uint32(len(pixelarray)); i++ {
		if !skipMap[i] {
			h.Write([]byte{pixelarray[i]})
		}
	}

	return h.Sum(nil)
}

func verifyMAC(kMac []byte, pixelarray []uint8, signatureIndices []uint32, width, height uint32, storedMAC []byte) bool {
	computedMAC := generateMAC(kMac, pixelarray, signatureIndices, width, height)
	return hmac.Equal(computedMAC, storedMAC)
}
