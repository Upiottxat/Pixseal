# Pixseal

**Self-verifying cryptographic steganography in Go.**

Pixseal encrypts text payloads with **AES-256-GCM**, derives image-bound keys via **Argon2id + HKDF-SHA256**, distributes ciphertext bits pseudo-randomly across RGB least significant bits (LSBs), and authenticates the entire pixel buffer with **HMAC-SHA256** inside a lossless PNG.

---

## Highlights

- **Authenticated Encryption**: AES-256-GCM with a fresh 12-byte random nonce per image.
- **Memory-Hard Key Derivation**: Argon2id (`t=3`, `64 MiB`, `4` threads) + HKDF-SHA256 domain separation (`KShuffle`, `KEncrypt`, `KMac`) bound to image dimensions (`width` × `height`).
- **Tamper & Wrong-Password Detection**: Constant-time HMAC-SHA256 verification over the pixel buffer and fast-fail header version check before key derivation.
- **Shuffled LSB Embedding**: PCG-shuffled RGB channel indices seeded from `KShuffle` (alpha channel untouched).
- **Automatic JPEG Orientation**: Reads EXIF `Orientation` (`0x0112`) and normalizes JPEGs to upright `*image.NRGBA` before embedding.

---

## Quick Start

### Prerequisites

- Go `1.27+` (see [go.mod](go.mod))

### Build

```bash
go build -o pixseal ./cmd/pixseal
```

Or run directly without building:

```bash
go run ./cmd/pixseal/main.go <command> [flags]
```

### Encrypt & Embed

```bash
pixseal encrypt \
  --image ./example/image.jpg \
  --password "my-secret-pass" \
  --data "Hello from Pixseal" \
  --outputdir ./out/image.png
```

### Verify & Decrypt

```bash
pixseal decrypt \
  --image ./out/image.png \
  --password "my-secret-pass"
```

---

## CLI Commands

| Command | Purpose | Key Flags |
|---|---|---|
| `encrypt` | Encrypt text and embed into PNG LSBs | `--image`, `--password`, `--data`, `--outputdir` |
| `decrypt` | Verify version/MAC and decrypt payload | `--image`, `--password` |
| `open` | Inspect image metadata or pixel values | `--image`, `--info`, `--printimage` |
| `version` | Print Pixseal version (`1.0.0`) | — |
| `help` | Show CLI usage and flags | — |

See [docs/cli-reference.md](docs/cli-reference.md) for full flag descriptions and defaults.

---

## How It Works

```text
Input Image (JPEG/PNG)
  │
  ├─► EXIF Orientation Normalize ──► *image.NRGBA (upright)
  │
  ├─► Argon2id + HKDF(width, height) ──► KShuffle (16B), KEncrypt (32B), KMac (16B)
  │
  ├─► HeaderIndices [0:1500] ──► Version + 32B Salt + 12B Nonce + 4B DataLen
  │
  ├─► DataPixelIndicesRGB [1500:] (PCG shuffled) ──► AES-256-GCM Ciphertext LSBs
  │
  └─► HMAC-SHA256 Sign ──► Embedded at HeaderIndices [0:256] ──► Lossless PNG
```

### Header Layout (`HeaderIndices[0:1500]`)

| Bit Range | Size | Field |
|---|---|---|
| `0:256` | 32 bytes | HMAC-SHA256 signature |
| `256:304` | 6 bytes | Version (zero-padded ASCII) |
| `304:560` | 32 bytes | Argon2id salt |
| `560:656` | 12 bytes | AES-GCM nonce |
| `656:688` | 4 bytes | Ciphertext byte length (`uint32` big-endian) |
| `688:1500` | 812 bits | Reserved |

---

## Project Structure

```text
cmd/pixseal/          CLI entrypoint
docs/                 Architecture, security model, and CLI docs
internal/
  binaryCodes/        Bit/byte conversions and LSB read/write
  buffer/             NRGBA conversion and PNG encoding
  croptox/            Argon2id, HKDF-SHA256, and AES-256-GCM
  encryption/         Encrypt and decrypt pipelines
  header/             Header serialization and parsing
  read/               Image decoding and EXIF orientation handling
  selection/          Channel indexing and PCG shuffling
  signature/          HMAC-SHA256 signing and verification
  version/            Application version constant
```

## Documentation

- [Architecture](docs/architecture.md) — Package dependencies, data flow, and pixel layout
- [Security Model](docs/security.md) — Cryptographic primitives, key separation, and constraints
- [CLI Reference](docs/cli-reference.md) — Commands, flags, and examples
- [Roadmap](docs/roadmap.md) — Planned improvements for `v1.0.1` and `v1.1.0`

## License

Licensed under the [MIT License](LICENSE).

## Author

Created by **Abhishek Saini** ([Upiottxat](https://github.com/Upiottxat)).
