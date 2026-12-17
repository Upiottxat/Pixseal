# Pixseal Architecture

Pixseal is a CLI application written in Go for self-verifying cryptographic steganography. It embeds AES-256-GCM encrypted payloads into the least significant bits (LSBs) of lossless PNG images and verifies integrity with HMAC-SHA256 before decryption.

## Package Structure

```text
cmd/pixseal/main.go          CLI entrypoint and flag parsing
internal/
├── binaryCodes/binary.go    Bit/byte conversions and LSB read/write
├── buffer/buffer.go         NRGBA conversion and PNG encoding
├── croptox/
│   ├── derive.go            Salt generation, Argon2id, and HKDF-SHA256
│   └── KEncryption.go       AES-256-GCM encryption and decryption
├── encryption/
│   ├── encrypt.go           Encrypt pipeline orchestration
│   └── decrypt.go           Decrypt pipeline orchestration
├── header/Header.go         Header serialization and parsing
├── read/open.go             JPEG/PNG decoding and EXIF orientation normalization
├── selection/Selection.go   Header/data channel indexing and PCG shuffling
├── signature/signature.go   HMAC-SHA256 signing and verification
└── version/version.go       Application version constant ("1.0.0")
```

## Package Dependencies

```mermaid
flowchart TD
    CLI["cmd/pixseal/main.go"] --> ENC["internal/encryption"]
    CLI --> READ["internal/read"]
    CLI --> VER["internal/version"]

    ENC --> BIN["internal/binaryCodes"]
    ENC --> BUF["internal/buffer"]
    ENC --> CRYP["internal/croptox"]
    ENC --> HDR["internal/header"]
    ENC --> READ
    ENC --> SEL["internal/selection"]
    ENC --> SIG["internal/signature"]

    HDR --> BIN
    HDR --> VER
    SIG --> BIN
```

## Data Flow

### Encryption (`encrypt`)

1. **Image Load & Normalize** ([open.go](file:///mnt/d/GO/Pixseal/internal/read/open.go)):
   - Reads JPEG EXIF `Orientation` tag (`0x0112`) if present, decodes the image, and applies rotation/flip into `*image.NRGBA` so dimensions and pixels are upright.
2. **Key Derivation** ([derive.go](file:///mnt/d/GO/Pixseal/internal/croptox/derive.go)):
   - Generates a 32-byte random salt.
   - Derives a 32-byte master key via Argon2id and expands `KShuffle` (16 bytes), `KEncrypt` (32 bytes), and `KMac` (16 bytes) via HKDF-SHA256 bound to image `width` and `height`.
3. **Channel Selection & Shuffling** ([Selection.go](file:///mnt/d/GO/Pixseal/internal/selection/Selection.go)):
   - Converts the `*image.NRGBA` pixel buffer (`R, G, B, A` per pixel) into RGB channel indices (skipping alpha).
   - Reserves the first 1,500 RGB channels as `HeaderIndices` (deterministic, unshuffled).
   - Shuffles the remaining RGB channels (`DataPixelIndicesRGB`) with `math/rand/v2` PCG seeded from `KShuffle[:8]`.
4. **Payload Encryption & Embedding** ([KEncryption.go](file:///mnt/d/GO/Pixseal/internal/croptox/KEncryption.go), [binary.go](file:///mnt/d/GO/Pixseal/internal/binaryCodes/binary.go)):
   - Encrypts plaintext with AES-256-GCM (`KEncrypt`), producing a 12-byte `nonce` and `ciphertext`.
   - Embeds `ciphertext` bits into the LSBs of `DataPixelIndicesRGB`.
5. **Header & Signature** ([Header.go](file:///mnt/d/GO/Pixseal/internal/header/Header.go), [signature.go](file:///mnt/d/GO/Pixseal/internal/signature/signature.go)):
   - Writes version, salt, nonce, and ciphertext length into `HeaderIndices[256:688]`.
   - Computes HMAC-SHA256 (`KMac`) over `width`, `height`, and all bytes of `pixelarray` excluding `HeaderIndices[:256]`, then embeds the 256-bit MAC into `HeaderIndices[:256]`.
6. **Output** ([buffer.go](file:///mnt/d/GO/Pixseal/internal/buffer/buffer.go)):
   - Creates parent directories if needed and writes a lossless PNG.

### Decryption (`decrypt`)

1. **Image Load & Header Parse**: Opens the PNG, extracts `HeaderIndices` (`[:1500]`), and reads `version`, `salt`, `nonce`, and `dataLen`.
2. **Version Check**: Fails immediately if `version != version.Version` (`"1.0.0"`), avoiding Argon2id computation on non-Pixseal images.
3. **Key Derivation & MAC Verification**: Derives keys from `password`, `salt`, `width`, `height` and verifies the 256-bit HMAC-SHA256 signature before unshuffling data channels.
4. **Unshuffle & Decrypt**: Rebuilds `DataPixelIndicesRGB` using `KShuffle`, extracts `dataLen * 8` LSBs, converts to bytes, and decrypts with AES-256-GCM (`KEncrypt`).

## Pixel Header Layout

The first 1,500 RGB channels (500 pixels × 3 channels, 1 bit per channel) are reserved for the header:

| Bit Range | Size | Field | Encoding |
|---|---|---|---|
| `0:256` | 256 bits (32 B) | HMAC-SHA256 Signature | Raw MAC bytes |
| `256:304` | 48 bits (6 B) | Version | Zero-padded ASCII (e.g. `"1.0.0\x00"`) |
| `304:560` | 256 bits (32 B) | Salt | Random 32-byte salt |
| `560:656` | 96 bits (12 B) | Nonce | AES-GCM 12-byte nonce |
| `656:688` | 32 bits (4 B) | Data Length | Big-endian `uint32` ciphertext byte length |
| `688:1500` | 812 bits | Reserved | Unused |
