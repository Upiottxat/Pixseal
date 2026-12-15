package main

import (
	"fmt"
	"os"
	_ "os"
)

func main() {
	if len(os.Args) < 2 {
		printusage()
		return
	}
}

func printusage() {
	fmt.Println("Pexseal — Self-Verifying Cryptographic Steganography")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  Pexseal <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  version                             Print Mentor version")
	fmt.Println("  help                                Show available commands")
}
