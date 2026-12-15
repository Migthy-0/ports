//go:build linux

package ports

import (
	"fmt"
	"os/exec"

	"openports/internal/i18n"
)

// listenSockets runs `ss -tulpn` and parses its output.
// The command is run with separate arguments, never through a shell.
func listenSockets() ([]rawSocket, error) {
	out, err := exec.Command("ss", "-tulpn").Output()
	if err != nil {
		return nil, fmt.Errorf(i18n.T("ports.err.ss_failed"), err)
	}
	return parseSS(string(out))
}

// loadProcTable returns an empty process table: Linux reads process details
// straight from /proc instead of snapshotting them into a table.
func loadProcTable() (procTable, error) {
	return procTable{}, nil
}

// enrichSocket fills the Linux process fields from /proc.
func enrichSocket(r rawSocket, _ procTable) Port {
	p := Port{
		Port:     r.Port,
		Protocol: r.Protocol,
		PID:      r.PID,
		Process:  r.Process,
		IsDev:    DevPorts[r.Port],
	}
	if r.PID <= 0 {
		// We could not read the owner, so it belongs to root: unsafe to stop.
		p.Risk = RiskCritical
		p.RiskReason = "proceso de root; no puedo inspeccionarlo"
		return p
	}
	p.Command = readCmdline(r.PID)
	p.Cwd = readCwd(r.PID)
	p.IsMine = ownedByMe(r.PID)
	p.IsSystem = ownedByRoot(r.PID)

	scope, unit := procScope(r.PID)
	p.Unit = unit
	p.Risk, p.RiskReason = classifyRisk(p.Process, p.IsSystem, scope)
	return p
}
