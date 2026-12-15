// Command puertos is a terminal app that shows which processes are
// listening on the machine and lets you stop them.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/ui"
	"openports/internal/version"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("puertos", version.String())
		return
	}

	p := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "puertos:", err)
		os.Exit(1)
	}
}
