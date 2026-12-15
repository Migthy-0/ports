//go:build linux

package launch

import (
	"os/exec"
	"syscall"
)

const pythonBin = "python3"

// shellCommand runs the command through sh in its own process group, so the
// whole tree can be signalled at once.
func shellCommand(command string) *exec.Cmd {
	cmd := exec.Command("sh", "-c", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

func terminateTree(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
}

func killTree(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}

// detach puts the command in its own session, so it survives the TUI and a
// closed terminal or SSH session. The session leader is also the leader of
// its process group, so the tree can still be signalled with -pid.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
