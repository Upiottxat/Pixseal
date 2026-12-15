package main

import (
	"Pixseal/internal/version"
	"fmt"
	"os"
	_ "os"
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
	fmt.Println("Pexseal — Self-Verifying Cryptographic Steganography")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("Pexseal <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  version                             Print Mentor version")
	fmt.Println("  help                                Show available commands")
}
