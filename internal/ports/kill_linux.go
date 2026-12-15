//go:build linux

package ports

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"openports/internal/i18n"
)

// validatePIDOS checks the OS-specific safety rules for signalling a process:
// it must exist under /proc and belong to the current user.
func validatePIDOS(pid int) error {
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err != nil {
		return errors.New(i18n.T("ports.err.proc_gone", pid))
	}
	if !ownedByMe(pid) {
		return errors.New(i18n.T("ports.err.proc_not_yours", pid))
	}
	return nil
}

// signalTerm sends SIGTERM to the process.
func signalTerm(pid int) error {
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf(i18n.T("ports.err.kill_failed"), pid, err)
	}
	return nil
}
