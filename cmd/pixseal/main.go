package main

import (
	"Pixseal/internal/Read"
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
		data, err := Read.OpenImage(*imageurl)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening image: %v\n", err)
			os.Exit(1)
		}

		if *printimage {
			Read.PrintPixels(data.Img)
		}
		if *info {
			Read.PrintImageInfo(data)
		}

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
	fmt.Println("Pexseal <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  version                             Print Pixseal version")
	fmt.Println("  help                                Show available commands")
	fmt.Println("  open                                Read the image")


	fmt.Println("Flags for 'open'")
	fmt.Println("  --image <phase>          Path to the image (required)")
	fmt.Println("  --info                   Print the image information (default false)")
	fmt.Println("  --printimage             Print the pixel array of the image (default false)")

}
