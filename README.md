# Pixseal

Self-Verifying Cryptographic Steganography in Go.

Pixseal encrypts text payloads with AES-256-GCM, binds them to image dimensions and a per-image salt using Argon2id + HKDF-SHA256, shuffles the embedding order, signs the resulting pixel array with HMAC-SHA256, and embeds the data into the least significant bits (LSBs) of a lossless PNG image.

## How It Works

1. **Image Loading & Orientation**: Decodes JPEG or PNG inputs (`internal/read/open.go`). For JPEGs, reads the EXIF `Orientation` tag (`0x0112`) and normalizes pixels to upright `*image.NRGBA` before processing.
2. **Key Derivation**: Generates a 32-byte random salt and derives a 32-byte master key with Argon2id (`t=3`, `m=64 MiB`, `p=4`), then expands `KShuffle` (16 bytes), `KEncrypt` (32 bytes), and `KMac` (16 bytes) via HKDF-SHA256 bound to image `width` and `height` (`internal/croptox/derive.go`).
3. **Header & Shuffled LSB Embedding**:
   - Reserves the first 1,500 RGB channels (`HeaderIndices`) for metadata:
     - `0:256` — HMAC-SHA256 signature (256 bits)
     - `256:304` — Version (48 bits, zero-padded)
     - `304:560` — Salt (256 bits)
     - `560:656` — AES-GCM nonce (96 bits)
     - `656:688` — Ciphertext length in bytes (32 bits)
   - Shuffles the remaining RGB channel indices with PCG seeded from `KShuffle[:8]` and embeds the AES-256-GCM ciphertext (`internal/selection/Selection.go`).
4. **Integrity Verification**: Signs the entire pixel array (excluding the 256-bit signature region) with `KMac` (`internal/signature/signature.go`) and saves the output as a lossless PNG (`internal/buffer/buffer.go`).
5. **Decryption**: Reads and validates the header version, derives keys, verifies the HMAC-SHA256 signature before unshuffling, extracts the ciphertext, and decrypts with AES-256-GCM (`internal/encryption/decrypt.go`).

## Requirements

- Go (see `go.mod`)

## Usage

### Build

```bash
go build -o pixseal ./cmd/pixseal
```

Or run directly with `go run ./cmd/pixseal/main.go <command> [flags]`.

### Commands

#### `encrypt`

Encrypt and embed data into an image (outputs a lossless PNG):

```bash
go run ./cmd/pixseal/main.go encrypt \
  --image ./example/image.jpg \
  --password Hello \
  --data "This is a secret message" \
  --outputdir ./out/image.png
```

Flags:
- `--image <path>` — Path to the input image (required)
- `--password <pass>` — Password for encryption (required)
- `--data <text>` — Data to encrypt and embed (required)
- `--outputdir <path>` — Output PNG path (default `./out/image.png`)

#### `decrypt`

Verify and decrypt data from an encrypted PNG:

```bash
go run ./cmd/pixseal/main.go decrypt \
  --image ./out/image.png \
  --password Hello
```

Flags:
- `--image <path>` — Path to the encrypted PNG image (required)
- `--password <pass>` — Password for decryption (required)

#### `open`

Inspect an image's format, dimensions, or pixel values:

```bash
go run ./cmd/pixseal/main.go open --image ./example/image.jpg --info
```

Flags:
- `--image <path>` — Path to the image (required)
- `--info` — Print image format, dimensions, and color model
- `--printimage` — Print RGBA pixel values

#### `version` / `help`

```bash
go run ./cmd/pixseal/main.go version
go run ./cmd/pixseal/main.go help
```

## Project Structure

```text
cmd/pixseal/          CLI entrypoint
internal/
  binaryCodes/        Bit/byte conversion and LSB read/write
  buffer/             NRGBA conversion and PNG saving
  croptox/            Argon2id + HKDF key derivation and AES-256-GCM
  encryption/         Encrypt and decrypt orchestration
  header/             Header serialization and parsing
  read/               Image decoding and EXIF orientation normalization
  selection/          Header/data RGB channel selection and shuffling
  signature/          HMAC-SHA256 signing and verification
  version/            Application version constant
```
