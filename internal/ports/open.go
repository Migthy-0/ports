package ports

import (
	"errors"
	"os"
	"path/filepath"

	"openports/internal/i18n"
)

// OpenDir opens the directory in the user's file manager. The path is
// validated (absolute, exists, directory) and passed to the platform opener
// as a separate argument, never through a shell.
func OpenDir(path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return errors.New(i18n.T("ports.err.path_not_absolute"))
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return errors.New(i18n.T("ports.err.path_not_dir"))
	}
	return openWithSystem(path)
}
