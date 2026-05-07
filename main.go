package main

import (
	"fmt"
	"os"

	"github.com/mathstylish/initzr/internal/archive"
	"github.com/mathstylish/initzr/internal/prompt"
	"github.com/mathstylish/initzr/internal/spring"
)

func main() {
	fmt.Println("Fetching options from start.spring.io...")

	meta, err := spring.FetchMetadata()
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n❌ %v\n", err)
		os.Exit(1)
	}

	cfg, err := prompt.Run(meta)
	if err != nil {
		// User cancelled (Ctrl+C or Esc) — exit silently.
		os.Exit(0)
	}

	fmt.Println("\n⬇️  Generating project from start.spring.io...")

	zipData, err := spring.Download(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n❌ %v\n", err)
		os.Exit(1)
	}

	fmt.Println("📦 Extracting project...")

	if err := archive.Extract(zipData, "."); err != nil {
		fmt.Fprintf(os.Stderr, "\n❌ %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Project \"%s\" created successfully!\n", cfg.ArtifactID)
}
