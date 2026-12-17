package main

import (
	"Pixseal/internal/encryption"
	"Pixseal/internal/read"
	"Pixseal/internal/version"
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}
	switch os.Args[1] {
	case "help":
		printUsage()
	case "version":
		fmt.Printf("Pixseal Version %v\n", version.Version)
	case "open":
		opencmd := flag.NewFlagSet("open", flag.ExitOnError)
		imageurl := opencmd.String("image", "", "The image to open - path to the image (required)")
		printimage := opencmd.Bool("printimage", false, "Prints the pixel array of the image (default false)")
		info := opencmd.Bool("info", false, "Prints the image info  (default false)")
		if err := opencmd.Parse(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
			os.Exit(1)
		}
		if *imageurl == "" {
			fmt.Fprintln(os.Stderr, "Error: --image flag is required")
			opencmd.Usage()
			os.Exit(1)
		}
		data, err := read.OpenImage(*imageurl)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening image: %v\n", err)
			os.Exit(1)
		}

		if *printimage {
			read.PrintPixels(data.Img)
		}
		if *info {
			read.PrintImageInfo(data)
		}

	case "encrypt":
		encryptcmd := flag.NewFlagSet("Verify and encrypt data into the image", flag.ExitOnError)
		imageurl := encryptcmd.String("image", "", "The image to open - path to the image (required)")
		password := encryptcmd.String("password", "", "The password to encrypt  (required)")
		outputdir := encryptcmd.String("outputdir", "", "The output directory (default: \"\")")
		data := encryptcmd.String("data", "", "The data to encrypt  (required)")
		if err := encryptcmd.Parse(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
			os.Exit(1)
		}

		if *imageurl == "" {
			fmt.Fprintln(os.Stderr, "Error: --image flag is required")
			encryptcmd.Usage()
			os.Exit(1)
		}
		if *password == "" {
			fmt.Fprintln(os.Stderr, "Error: --password flag is required")
			encryptcmd.Usage()
			os.Exit(1)
		}
		if *data == "" {
			fmt.Fprintln(os.Stderr, "Error: --data is required")
			encryptcmd.Usage()
			os.Exit(1)
		}

		fmt.Printf("Pixseal Version %v\n", version.Version)

		err := encryption.Encrypt(*imageurl, *password, *data, *outputdir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error encrypting image: %v\n", err)
			os.Exit(1)
		}

	case "decrypt":
		decryptcmd := flag.NewFlagSet("decrypt", flag.ExitOnError)
		imageurl := decryptcmd.String("image", "", "The image to open - path to the image (required)")
		password := decryptcmd.String("password", "", "The password to decrypt (required)")
		if err := decryptcmd.Parse(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
			os.Exit(1)
		}
		if *imageurl == "" {
			fmt.Fprintln(os.Stderr, "Error: --image flag is required")
			decryptcmd.Usage()
			os.Exit(1)
		}
		if *password == "" {
			fmt.Fprintln(os.Stderr, "Error: --password flag is required")
			decryptcmd.Usage()
			os.Exit(1)
		}

		plaintext, err := encryption.Decrypt(*imageurl, *password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error decrypting image: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(plaintext)

	default:
		_, err := fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		if err != nil {
			return
		}
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Pixseal — Self-Verifying Cryptographic Steganography")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  pixseal <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  version    Print Pixseal version")
	fmt.Println("  help       Show available commands")
	fmt.Println("  open       Read and inspect an image")
	fmt.Println("  encrypt    Encrypt and embed data into an image")
	fmt.Println("  decrypt    Verify and decrypt data from an image")
	fmt.Println()
	fmt.Println("Flags for 'open':")
	fmt.Println("  --image <path>       Path to the image (required)")
	fmt.Println("  --info               Print image information (default false)")
	fmt.Println("  --printimage         Print the pixel array (default false)")
	fmt.Println()
	fmt.Println("Flags for 'encrypt':")
	fmt.Println("  --image <path>       Path to the input image (required)")
	fmt.Println("  --password <pass>    Password for encryption (required)")
	fmt.Println("  --data <text>        Data to encrypt and embed (required)")
	fmt.Println("  --outputdir <path>   Output PNG path (default \"./out/image.png\")")
	fmt.Println()
	fmt.Println("Flags for 'decrypt':")
	fmt.Println("  --image <path>       Path to the encrypted PNG image (required)")
	fmt.Println("  --password <pass>    Password for decryption (required)")
}
