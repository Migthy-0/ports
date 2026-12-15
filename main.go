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

	model := ui.New()
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	// Always stop what was launched, also when Run failed or was signalled.
	model.Shutdown()
	// Kept processes survive Shutdown: tell the user, on the normal terminal.
	if kept := model.KeptSummary(); len(kept) > 0 {
		for _, line := range kept {
			fmt.Println(line)
		}
		fmt.Println("ciérralo desde puertos con Enter, o con kill")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "puertos:", err)
		os.Exit(1)
	}
}
