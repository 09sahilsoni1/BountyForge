package initcmd

import (
	"fmt"

	"github.com/09sahilsoni1/BountyForge/internal/workspace"
)

func Run(target string) {

	if target == "" {
		fmt.Println("Usage:")
		fmt.Println("  bb init <target>")
		return
	}

	err := workspace.Create(target)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
