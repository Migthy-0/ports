//go:build linux

package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestYStopsContainerWithFakeCLI(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "stop.txt")
	script := "#!/bin/sh\necho \"$@\" > '" + record + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	m := viewWith(nil, 100)
	m.all = append(m.all, containerPort())
	m, _ = press(m, "enter")
	m, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("y no devolvió comando")
	}
	if m.screen != viewList {
		t.Error("y debe volver a la lista")
	}
	msg, ok := cmd().(containerStopMsg)
	if !ok {
		t.Fatalf("y en un contenedor debe lanzar containerStopMsg, obtuve %T", cmd())
	}
	if msg.err != nil {
		t.Fatalf("stop falló: %v", msg.err)
	}
	b, err := os.ReadFile(record)
	if err != nil {
		t.Fatalf("el CLI falso no se ejecutó: %v", err)
	}
	if got := strings.TrimSpace(string(b)); got != "stop pt-e2e" {
		t.Errorf("argumentos = %q, esperaba %q", got, "stop pt-e2e")
	}
	_, reload := feed(m, msg)
	if reload == nil {
		t.Error("tras detener debe recargarse la lista")
	}
}
