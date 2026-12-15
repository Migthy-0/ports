package ports

import (
	"os"
	"testing"

	"openports/internal/i18n"
)

// useEnglish switches to English and restores Spanish (the package TestMain
// default) afterwards.
func useEnglish(t *testing.T) {
	t.Helper()
	i18n.Set(i18n.EN)
	t.Cleanup(func() { i18n.Set(i18n.ES) })
}

func TestStopContainerMessagesInEnglish(t *testing.T) {
	useEnglish(t)
	err := StopContainer("docker", "bad name; rm")
	if err == nil || err.Error() != `invalid container name: "bad name; rm"` {
		t.Errorf("invalid name: %v", err)
	}
	err = StopContainer("lxc", "web")
	if err == nil || err.Error() != `unknown container CLI: "lxc"` {
		t.Errorf("unknown cli: %v", err)
	}
}

func TestKillMessagesInEnglish(t *testing.T) {
	useEnglish(t)
	if err := Kill(0); err == nil || err.Error() != "PID 0 is not valid" {
		t.Errorf("invalid pid: %v", err)
	}
	if err := Kill(os.Getpid()); err == nil || err.Error() != "I will not kill myself" {
		t.Errorf("self: %v", err)
	}
}

func TestRiskReasonsInEnglish(t *testing.T) {
	useEnglish(t)
	if _, r := classifyRisk("sshd", true, ""); r != "system service" {
		t.Errorf("critical reason = %q", r)
	}
	if _, r := classifyRisk("conmon", false, ""); r != "container infrastructure" {
		t.Errorf("infra reason = %q", r)
	}
}

func TestOpenDirMessagesInEnglish(t *testing.T) {
	useEnglish(t)
	if err := OpenDir("relative/path"); err == nil || err.Error() != "the path must be absolute" {
		t.Errorf("relative: %v", err)
	}
	if err := OpenDir("/definitely/not/here"); err == nil || err.Error() != "the path does not exist or is not a folder" {
		t.Errorf("missing: %v", err)
	}
}
