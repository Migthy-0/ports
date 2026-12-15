//go:build windows

package ports

import (
	"fmt"
	"os/exec"

	"openports/internal/i18n"
)

// winProcScript queries Win32_Service and Win32_Process in one call and emits
// a JSON array with one item per process: pid, name, cmd and svc (the service
// name when that pid runs a service, empty otherwise).
const winProcScript = `$svc=@{}; Get-CimInstance Win32_Service | Where-Object {$_.ProcessId -gt 0} | ForEach-Object { $svc[[int]$_.ProcessId]=$_.Name }; Get-CimInstance Win32_Process | ForEach-Object { [pscustomobject]@{ pid=[int]$_.ProcessId; name=$_.Name; cmd=$_.CommandLine; svc=$svc[[int]$_.ProcessId] } } | ConvertTo-Json -Compress`

// listenSockets runs `netstat -ano` and parses its output.
// The command is run with separate arguments, never through a shell.
func listenSockets() ([]rawSocket, error) {
	out, err := exec.Command("netstat", "-ano").Output()
	if err != nil {
		return nil, fmt.Errorf(i18n.T("ports.err.netstat_failed"), err)
	}
	return parseNetstat(string(out))
}

// loadProcTable snapshots process names, command lines and service names with
// a single PowerShell call.
func loadProcTable() (procTable, error) {
	out, err := exec.Command("powershell", "-NoProfile", "-Command", winProcScript).Output()
	if err != nil {
		return nil, fmt.Errorf(i18n.T("ports.err.proctable"), err)
	}
	return parseWindowsProcs(out)
}

// enrichSocket fills the Windows process fields from the process table.
func enrichSocket(r rawSocket, table procTable) Port {
	p := Port{
		Port:     r.Port,
		Protocol: r.Protocol,
		PID:      r.PID,
		IsDev:    DevPorts[r.Port],
	}
	info, ok := table[r.PID]
	if !ok {
		// The process vanished between the two snapshots: report the port
		// honestly, with no process name or ownership claim.
		p.Risk, p.RiskReason = classifyRisk("", false, "")
		return p
	}
	p.Process = info.Name
	p.Command = info.Cmd
	// Windows does not expose the working directory, so Cwd stays empty and
	// the UI renders it as "sin proyecto" instead of inventing one.
	isSystem := info.Svc != ""
	scope := ""
	if isSystem {
		scope = "system"
		p.Unit = info.Svc
	}
	p.IsSystem = isSystem
	// Ownership is not verified on Windows, so IsMine stays false.
	p.Risk, p.RiskReason = classifyRisk(p.Process, isSystem, scope)
	return p
}
