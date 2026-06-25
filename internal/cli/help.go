package cli

import "fmt"

func Help() {

	fmt.Println("===================================")
	fmt.Println("        BountyForge v0.1.0")
	fmt.Println("===================================")
	fmt.Println()

	fmt.Println("Usage:")
	fmt.Println("  bb version")
	fmt.Println("  bb help")
	fmt.Println("  bb init <target>")
	fmt.Println("  bb doctor")
	fmt.Println("  bb recon <target>")
	fmt.Println()
}
