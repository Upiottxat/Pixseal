# Pixseal CLI Reference

## Invocation

Run with `go run`:
```bash
go run ./cmd/pixseal/main.go <command> [flags]
```

Or build a binary first:
```bash
go build -o pixseal ./cmd/pixseal
./pixseal <command> [flags]
```

---

## Commands

### `encrypt`

Encrypts a text payload and embeds it into an image, writing a lossless PNG output.

```bash
pixseal encrypt --image <path> --password <pass> --data <text> [--outputdir <path>]
```

| Flag | Required | Default | Description |
|---|---|---|---|
| `--image` | Yes | `""` | Path to the input image (JPEG or PNG) |
| `--password` | Yes | `""` | Password used for key derivation |
| `--data` | Yes | `""` | Plaintext string to encrypt and embed |
| `--outputdir` | No | `"./out/image.png"` | Output PNG file path |

---

### `decrypt`

Verifies the header version and HMAC-SHA256 signature, then decrypts and prints the embedded payload.

```bash
pixseal decrypt --image <path> --password <pass>
```

| Flag | Required | Default | Description |
|---|---|---|---|
| `--image` | Yes | `""` | Path to the encrypted PNG image |
| `--password` | Yes | `""` | Password used during encryption |

---

### `open`

Decodes an image (applying JPEG EXIF orientation if present) and optionally prints metadata or pixel values.

```bash
pixseal open --image <path> [--info] [--printimage]
```

| Flag | Required | Default | Description |
|---|---|---|---|
| `--image` | Yes | `""` | Path to the image (JPEG or PNG) |
| `--info` | No | `false` | Print format, dimensions, and color model |
| `--printimage` | No | `false` | Print RGBA values for every pixel |

---

### `version`

Prints the current Pixseal version (`Pixseal Version 1.0.0`).

```bash
pixseal version
```

---

### `help`

Prints the CLI usage summary and available flags.

```bash
pixseal help
```
