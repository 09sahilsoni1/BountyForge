package main

import (
	"fmt"
	"os"
)

const Version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("BountyForge")
		fmt.Println("Usage:")
		fmt.Println("  bb version")
		fmt.Println("  bb init <target>")
		fmt.Println("  bb recon <target>")
		return
	}

	switch os.Args[1] {

	case "version":
		fmt.Println("BountyForge v" + Version)

	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}
