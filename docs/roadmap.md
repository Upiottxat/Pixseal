# Pixseal Roadmap

Planned improvements beyond `v1.0.0`.

---

## `v1.0.1` — Test Coverage & Reliability

- Add standard-library `testing` unit and integration suites across all `internal/` packages targeting **≥ 80% statement coverage** (`go test -cover ./...`).
- Cover edge cases for bit/byte encoding, Argon2id/HKDF key derivation, AES-256-GCM, header serialization, HMAC-SHA256 verification, JPEG EXIF orientation normalization, and end-to-end `encrypt` → `decrypt`.

---

## `v1.1.0` — Security & Cryptographic Hygiene

### 1. Hidden Interactive Password Input
- Decouple password entry from the `--password` CLI flag using `golang.org/x/term.ReadPassword` for hidden interactive prompts.
- Support non-interactive fallback via `PIXSEAL_PASSWORD` environment variable or stdin pipe so secrets never appear in shell history or process listings (`ps`).

### 2. ChaCha8 PRNG for Channel Shuffling
- Replace `rand.NewPCG` in [Selection.go](../internal/selection/Selection.go) with Go's built-in `math/rand/v2` `rand.NewChaCha8`.
- Expand `KShuffle` in [derive.go](../internal/croptox/derive.go) from 16 bytes (64-bit seed) to 32 bytes (`[32]byte` ChaCha8 seed) for stronger permutation hygiene.

### 3. Header Scattering / Offset Obfuscation *(Format v1.1.0)*
- Replace the fixed `HeaderIndices[0:1500]` block at pixel 0 with an image-dimension-bound deterministic offset/scattering scheme.
- Prevents basic structural/visual analyzers from immediately detecting embedded metadata at the start of the pixel buffer.
- Requires bumping `version.Version` (e.g. `"1.1.0"`) while optionally retaining `1.0.0` read compatibility on `decrypt`.
