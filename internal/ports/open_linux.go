//go:build linux

package ports

import (
	"fmt"
	"os/exec"

	"openports/internal/i18n"
)

// openWithSystem opens the directory with xdg-open, passing the path as a
// separate argument so the shell never interprets it.
func openWithSystem(path string) error {
	if err := exec.Command("xdg-open", path).Start(); err != nil {
		return fmt.Errorf(i18n.T("ports.err.open_dir"), err)
	}
	return nil
}
