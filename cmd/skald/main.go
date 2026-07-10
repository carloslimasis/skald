// Command skald is a brag-document CLI/TUI.
//
// This entrypoint is a Phase 0 placeholder: it wires up config resolution and
// version metadata so the foundation compiles and runs end to end. The real
// cobra + fang command tree is built in the CLI track and will replace main.
package main

import (
	"fmt"
	"os"

	"github.com/carloslimasis/skald/internal/config"
	"github.com/carloslimasis/skald/internal/version"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println(version.String())
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "skald: failed to resolve paths:", err)
		os.Exit(1)
	}

	fmt.Println(version.String())
	fmt.Println("database:", cfg.DatabasePath)
	fmt.Println("config:  ", cfg.ConfigDir)
	fmt.Println()
	fmt.Println("Fundação (Fase 0) pronta. CLI e TUI chegam nas próximas tracks.")
}
