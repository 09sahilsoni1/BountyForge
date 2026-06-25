package workspace

import (
	"fmt"
	"os"
	"path/filepath"
)

var folders = []string{
	"Scope",
	"Recon",
	"URLs",
	"JS",
	"Secrets",
	"Ports",
	"Nuclei",
	"Reports",
	"Notes",
	"Burp",
	"Screenshots",
}

func Create(target string) error {

	base := filepath.Join("Targets", target)

	for _, folder := range folders {

		path := filepath.Join(base, folder)

		err := os.MkdirAll(path, 0755)
		if err != nil {
			return err
		}

		fmt.Printf("[+] Created: %s\n", path)
	}

	fmt.Println()
	fmt.Println("✅ Workspace created successfully!")

	return nil
}
