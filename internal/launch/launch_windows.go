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

// detach starts the command in a new process group without a console.
func detach(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags = 0x00000200 | 0x00000008 // CREATE_NEW_PROCESS_GROUP | DETACHED_PROCESS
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
