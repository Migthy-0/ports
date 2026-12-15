//go:build windows

package ports

import (
	"fmt"
	"os/exec"

	"openports/internal/i18n"
)

// openWithSystem opens the directory with Explorer. The exit code is ignored:
// Explorer may return non-zero even after opening the folder successfully.
func openWithSystem(path string) error {
	if err := exec.Command("explorer", path).Start(); err != nil {
		return fmt.Errorf(i18n.T("ports.err.open_dir"), err)
	}
	return nil
}
