package selection

import (
	"encoding/binary"
	"errors"
	"fmt"
	rand2 "math/rand/v2"
)

type imagePixelData struct {
	HeaderIndices       []uint32
	DataPixelIndicesRGB []uint32
}

func Selector(pixelarray []uint8, kShuffle []byte) (*imagePixelData, error) {
	totalPixels := len(pixelarray) / 4
	totalRGBChannels := totalPixels * 3
	if totalRGBChannels < 1500 {
		return nil, errors.New("pixel length of the image is very short consider at least 40x40 image")
	}
	fmt.Printf("%v  numbers of characters can be stored in this image approx", ((totalRGBChannels-1500)/8)/7)

	allRGBIndices := make([]uint32, totalRGBChannels)
	idx := 0
	for p := 0; p < totalPixels; p++ {
		base := uint32(p * 4)
		allRGBIndices[idx] = base       // R
		allRGBIndices[idx+1] = base + 1 // G
		allRGBIndices[idx+2] = base + 2 // B
		idx += 3
	}
	headerIndices := allRGBIndices[:1500]
	dataIndices := allRGBIndices[1500:]
	seed := binary.LittleEndian.Uint64(kShuffle[:8])
	rng := rand2.New(rand2.NewPCG(seed, seed))

	rng.Shuffle(len(dataIndices), func(i, j int) {
		dataIndices[i], dataIndices[j] = dataIndices[j], dataIndices[i]
	})
	return &imagePixelData{
		HeaderIndices:       headerIndices,
		DataPixelIndicesRGB: dataIndices,
	}, nil
}

func HeaderRGBIndices(pixelarray []uint8) ([]uint32, error) {
	if (len(pixelarray)/4)*3 < 1500 {
		return nil, errors.New("pixel length of the image is very short consider at least 40x40 image")
	}
	indices := make([]uint32, 1500)
	for p := 0; p < 500; p++ {
		base := uint32(p * 4)
		indices[p*3] = base
		indices[p*3+1] = base + 1
		indices[p*3+2] = base + 2
	}
	return indices, nil
}
