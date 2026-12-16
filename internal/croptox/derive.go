package croptox

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/hkdf"
)

type Keys struct {
	KShuffle []byte
	KEncrypt []byte
	KMac     []byte
}

func GenerateSalts() ([]byte, error) {
	salt := make([]byte, 32)
	_, err := rand.Read(salt)
	if err != nil {
		return nil, err

	}
	return salt, nil

}
func DeriveKeys(password string, salt []byte, width, height uint32) (*Keys, error) {
	if len(salt) < 16 {
		return nil, fmt.Errorf("salt too short - salt must be at least 16 bytes")
	}
	masterkey := argon2.IDKey(
		[]byte(password), salt, 3, 64*1024, 4, 32)
	defer clear(masterkey)
	context := make([]byte, 8)
	binary.BigEndian.PutUint32(context[0:4], uint32(width))
	binary.BigEndian.PutUint32(context[4:8], uint32(height))

	derive := func(info string, length int) ([]byte, error) {
		reader := hkdf.New(sha256.New, masterkey, nil, append([]byte(info), context...))
		key := make([]byte, length)

		_, err := io.ReadFull(reader, key)
		if err != nil {
			return nil, err

		}
		return key, nil

	}
	KShuffle, err := derive("Pixseal/K_Shuffle/v1", 16)
	if err != nil {
		return nil, err

	}
	KEncrypt, err := derive("Pixseal/K_Encrypt/v1", 32)
	if err != nil {
		return nil, err
	}
	KMac, err := derive("Pixseal/K_Mac/v1", 16)
	if err != nil {
		return nil, err

	}
	return &Keys{
		KShuffle,
		KEncrypt,
		KMac,
	}, nil
}
