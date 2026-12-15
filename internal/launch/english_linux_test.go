//go:build linux

package launch

import (
	"strings"
	"testing"
)

func TestEarlyExitMessageInEnglish(t *testing.T) {
	useEnglish(t)
	l := New()
	spec := Spec{Port: freePort(t), Dir: t.TempDir(), Command: "echo boom; exit 3"}
	err := l.Start(spec)
	if err == nil {
		t.Fatal("Start() should fail")
	}
	if !strings.Contains(err.Error(), "the command exited before opening port") ||
		!strings.Contains(err.Error(), "(code 3)") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("early exit: %v", err)
	}
}
