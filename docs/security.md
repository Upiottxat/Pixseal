# Pixseal Security Model

## Cryptographic Primitives

| Purpose | Algorithm | Parameters | Source |
|---|---|---|---|
| Password KDF | Argon2id | `time=3`, `memory=64 MiB` (`64*1024` KiB), `threads=4`, `keyLen=32` | [derive.go](file:///mnt/d/GO/Pixseal/internal/croptox/derive.go) |
| Key Expansion | HKDF-SHA256 | Domain-separated `info` + `width \|\| height` (8-byte big-endian) | [derive.go](file:///mnt/d/GO/Pixseal/internal/croptox/derive.go) |
| Symmetric Encryption | AES-256-GCM | 32-byte `KEncrypt`, 12-byte random nonce | [KEncryption.go](file:///mnt/d/GO/Pixseal/internal/croptox/KEncryption.go) |
| Integrity / Auth | HMAC-SHA256 | 16-byte `KMac` over `width \|\| height \|\| pixels (excluding MAC indices)` | [signature.go](file:///mnt/d/GO/Pixseal/internal/signature/signature.go) |
| Channel Permutation | PCG (`math/rand/v2`) | Seeded with `KShuffle[:8]` | [Selection.go](file:///mnt/d/GO/Pixseal/internal/selection/Selection.go) |

## Key Separation & Context Binding

From the 32-byte Argon2id master key (which is cleared via `defer clear(masterkey)`), HKDF-SHA256 derives three independent subkeys bound to the image dimensions (`width`, `height`):

- `Pixseal/K_Shuffle/v1` (16 bytes) — seeds the PCG permutation of `DataPixelIndicesRGB`
- `Pixseal/K_Encrypt/v1` (32 bytes) — AES-256-GCM encryption/decryption key
- `Pixseal/K_Mac/v1` (16 bytes) — HMAC-SHA256 key

Binding the keys to `width` and `height` prevents transplanting a valid header + payload into an image of different dimensions.

## Verification Order on Decrypt

`Decrypt` validates inputs in order of cost:
1. Minimum image size (`>= 1500` RGB channels)
2. Header `version` match against `version.Version` (fast-fail before Argon2id)
3. Argon2id + HKDF key derivation
4. Constant-time HMAC-SHA256 check (`hmac.Equal`) over the pixel array
5. Payload bounds check (`0 < dataLen*8 <= len(DataPixelIndicesRGB)`)
6. AES-256-GCM authenticated decryption

## Operational Constraints & Limitations

- **Lossless Output Required**: Steganographic data is stored in pixel LSBs. Re-encoding or compressing the output PNG as JPEG or resizing/cropping it will invalidate the HMAC and corrupt the payload.
- **EXIF Stripping**: JPEG inputs are normalized to upright `*image.NRGBA` and saved as PNG without EXIF metadata.
- **Steganalysis**: LSB embedding with PCG shuffling distributes payload bits pseudo-randomly across RGB channels, but it is not designed to defeat statistical steganalysis against large payloads.
