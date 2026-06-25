package cli

import (
	"fmt"
	"os"

	"github.com/09sahilsoni1/BountyForge/internal/initcmd"
)

const AppVersion = "0.1.0"

func Execute() {

	args := os.Args

	if len(args) < 2 {
		Help()
		return
	}

	switch args[1] {

	case "version":
		VersionCmd()

	case "help":
		Help()

	case "init":

		if len(args) < 3 {
			fmt.Println("Usage: bb init <target>")
			return
		}

		initcmd.Run(args[2])

	default:

		fmt.Printf("Unknown command: %s\n\n", args[1])
		Help()

	}
}
