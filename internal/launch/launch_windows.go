//go:build windows

package launch

import (
	"os/exec"
	"strconv"
	"syscall"
)

const pythonBin = "python"

// shellCommand runs the command through cmd /C. The command line is passed
// verbatim so Go does not re-quote it.
func shellCommand(command string) *exec.Cmd {
	cmd := exec.Command("cmd")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd /C "` + command + `"`}
	return cmd
}

func terminateTree(cmd *exec.Cmd) {
	taskkill(cmd, false)
}

func killTree(cmd *exec.Cmd) {
	taskkill(cmd, true)
}

func taskkill(cmd *exec.Cmd, force bool) {
	if cmd.Process == nil {
		return
	}
	args := []string{"/PID", strconv.Itoa(cmd.Process.Pid), "/T"}
	if force {
		args = append(args, "/F")
	}
	_ = exec.Command("taskkill", args...).Run()
}
