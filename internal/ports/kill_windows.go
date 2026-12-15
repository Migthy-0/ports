//go:build windows

package ports

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"openports/internal/i18n"
)

// validatePIDOS refuses the Windows system processes that must never be
// signalled and verifies the process still exists.
func validatePIDOS(pid int) error {
	if pid == 0 {
		return errors.New(i18n.T("ports.err.pid0_idle"))
	}
	if pid == 4 {
		return errors.New(i18n.T("ports.err.pid4_system"))
	}
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/NH", "/FO", "CSV").Output()
	if err != nil {
		return fmt.Errorf(i18n.T("ports.err.proc_check"), pid, err)
	}
	if !tasklistHasPID(string(out), pid) {
		return errors.New(i18n.T("ports.err.proc_gone", pid))
	}
	return nil
}

// tasklistHasPID reports whether the CSV output of tasklist contains the pid.
func tasklistHasPID(out string, pid int) bool {
	want := strconv.Itoa(pid)
	r := csv.NewReader(strings.NewReader(out))
	r.FieldsPerRecord = -1
	for {
		rec, err := r.Read()
		if err != nil {
			return false
		}
		if len(rec) > 1 && rec[1] == want {
			return true
		}
	}
}

// signalTerm stops the process tree with taskkill and surfaces stderr honestly.
func signalTerm(pid int) error {
	out, err := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T").CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(i18n.T("ports.err.kill_failed_msg", pid, msg))
	}
	return nil
}
