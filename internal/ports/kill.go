package ports

import (
	"errors"
	"os"

	"openports/internal/i18n"
)

// Kill validates the PID and asks the OS to terminate the process.
func Kill(pid int) error {
	if pid <= 1 {
		return errors.New(i18n.T("ports.err.pid_invalid", pid))
	}
	if pid == os.Getpid() {
		return errors.New(i18n.T("ports.err.kill_self"))
	}
	if err := validatePIDOS(pid); err != nil {
		return err
	}
	return signalTerm(pid)
}
