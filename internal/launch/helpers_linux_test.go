//go:build linux

package launch

import (
	"os"
	"path/filepath"
	"testing"
)

// touchExecutable creates an empty executable file so exec.LookPath finds it.
func touchExecutable(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestDetectContainerCLIPrefersDockerThenPodman(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if got := detectContainerCLI(); got != "docker" {
		t.Errorf("sin ninguna instalada esperaba el valor por defecto docker, obtuve %q", got)
	}
	touchExecutable(t, dir, "podman")
	if got := detectContainerCLI(); got != "podman" {
		t.Errorf("con solo podman instalado esperaba podman, obtuve %q", got)
	}
	touchExecutable(t, dir, "docker")
	if got := detectContainerCLI(); got != "docker" {
		t.Errorf("con ambas esperaba docker, obtuve %q", got)
	}
}
