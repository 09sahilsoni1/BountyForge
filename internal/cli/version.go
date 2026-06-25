package cli

import "fmt"

func VersionCmd() {
	fmt.Println("BountyForge v" + AppVersion)
}
