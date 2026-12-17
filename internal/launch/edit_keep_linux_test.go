//go:build linux

package launch

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestSetKeepTurnsOnKeepAndSurvivesStopAll(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	port := freePort(t)
	dir := t.TempDir()
	cmd := helperCommand(t, "")
	t.Cleanup(func() { l.Stop(port) })
	spec := Spec{Port: port, Dir: dir, Command: cmd}

	if err := l.Start(spec); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	if got, ok := l.SpecOf(port); !ok || got.Port != port || got.Dir != dir || got.Command != cmd || got.Keep {
		t.Fatalf("SpecOf() = %+v, %v", got, ok)
	}

	if err := l.SetKeep(port, true); err != nil {
		t.Fatalf("SetKeep(true) = %v", err)
	}
	if !listening(port) {
		t.Fatal("el puerto debía seguir escuchando tras SetKeep(true)")
	}
	if got := l.Kept(); len(got) != 1 || got[0] != port {
		t.Errorf("Kept() = %v, esperaba [%d]", got, port)
	}
	if !l.Running(port) {
		t.Error("Running() debe ser true tras SetKeep(true)")
	}
	path := l.LogPath(port)
	if path == "" || path != LogFile(port) {
		t.Errorf("LogPath() = %q, esperaba %q", path, LogFile(port))
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("el log debía existir en %q: %v", path, err)
	}
	if got, ok := l.SpecOf(port); !ok || !got.Keep || got.Port != port || got.Dir != dir || got.Command != cmd {
		t.Errorf("SpecOf() tras SetKeep = %+v, %v", got, ok)
	}

	l.StopAll()
	if !listening(port) {
		t.Fatal("el proceso mantenido debía seguir escuchando tras StopAll()")
	}
	l.Stop(port)
	waitUntil(t, "Stop cierra el puerto mantenido", func() bool { return !listening(port) })
}

func TestSetKeepTurnsOffKeepAndStopAllClosesIt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	port := freePort(t)
	t.Cleanup(func() { l.Stop(port) })
	spec := Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, ""), Keep: true}

	if err := l.Start(spec); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	if err := l.SetKeep(port, false); err != nil {
		t.Fatalf("SetKeep(false) = %v", err)
	}
	if len(l.Kept()) != 0 {
		t.Errorf("Kept() = %v, esperaba vacío", l.Kept())
	}
	if l.LogPath(port) != "" {
		t.Errorf("LogPath() = %q, esperaba vacío", l.LogPath(port))
	}
	if !l.Running(port) {
		t.Error("Running() debe ser true tras SetKeep(false)")
	}
	if got, ok := l.SpecOf(port); !ok || got.Keep {
		t.Errorf("SpecOf() tras SetKeep(false) = %+v, %v", got, ok)
	}
	l.StopAll()
	waitUntil(t, "StopAll cierra el puerto ya no mantenido", func() bool { return !listening(port) })
	if l.Running(port) {
		t.Error("Running() sigue true después de StopAll()")
	}
}

func TestSetKeepSameModeDoesNotRestart(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	port := freePort(t)
	t.Cleanup(func() { l.Stop(port) })
	if err := l.Start(Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, "")}); err != nil {
		t.Fatalf("Start() = %v", err)
	}

	l.mu.Lock()
	before := l.procs[port]
	l.mu.Unlock()
	if before == nil {
		t.Fatal("el proceso no quedó registrado")
	}
	pid := before.cmd.Process.Pid
	if err := l.SetKeep(port, false); err != nil {
		t.Fatalf("SetKeep(false) en el mismo modo = %v", err)
	}
	l.mu.Lock()
	after := l.procs[port]
	l.mu.Unlock()
	if after != before || after.cmd.Process.Pid != pid {
		t.Errorf("SetKeep en el mismo modo reinició el proceso: pid %d -> %d", pid, after.cmd.Process.Pid)
	}

	if err := l.SetKeep(port, true); err != nil {
		t.Fatalf("SetKeep(true) = %v", err)
	}
	l.mu.Lock()
	keptBefore := l.procs[port]
	l.mu.Unlock()
	keptPID := keptBefore.cmd.Process.Pid
	if err := l.SetKeep(port, true); err != nil {
		t.Fatalf("SetKeep(true) en el mismo modo = %v", err)
	}
	l.mu.Lock()
	keptAfter := l.procs[port]
	l.mu.Unlock()
	if keptAfter != keptBefore || keptAfter.cmd.Process.Pid != keptPID {
		t.Errorf("SetKeep(true) repetido reinició el proceso: pid %d -> %d", keptPID, keptAfter.cmd.Process.Pid)
	}
}

func TestSetKeepUnknownPortReportsIt(t *testing.T) {
	l := New()
	port := freePort(t)
	err := l.SetKeep(port, true)
	if err == nil {
		t.Fatal("SetKeep en un puerto desconocido debía fallar")
	}
	want := fmt.Sprintf("el puerto %d no fue levantado desde aquí", port)
	if err.Error() != want {
		t.Errorf("err = %q, esperaba %q", err, want)
	}
	if _, ok := l.SpecOf(port); ok {
		t.Error("SpecOf() de un puerto desconocido debe devolver false")
	}
}

func TestSetKeepUnknownPortMessageInEnglish(t *testing.T) {
	useEnglish(t)
	l := New()
	port := freePort(t)
	err := l.SetKeep(port, true)
	if err == nil {
		t.Fatal("SetKeep on an unknown port should fail")
	}
	want := fmt.Sprintf("port %d was not started from here", port)
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

func TestSetKeepRestartFailureReportsBothFacts(t *testing.T) {
	l := New()
	port := freePort(t)
	dir := t.TempDir()
	cmd := helperCommand(t, "")
	if err := l.Start(Spec{Port: port, Dir: dir, Command: cmd}); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatalf("os.Remove(%q) = %v", dir, err)
	}

	err := l.SetKeep(port, true)
	if err == nil {
		t.Fatal("SetKeep debía fallar al relanzar en una carpeta borrada")
	}
	msg := err.Error()
	wantPrefix := fmt.Sprintf("el puerto %d se detuvo pero no se pudo relanzar", port)
	if !strings.Contains(msg, wantPrefix) {
		t.Errorf("el error no dice que se detuvo y no se pudo relanzar: %q", msg)
	}
	if !strings.Contains(msg, "no existe") {
		t.Errorf("el error no incluye la razón real de Start: %q", msg)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("el error debía envolver el error real de Start: %v", err)
	}
	waitUntil(t, "el puerto queda cerrado tras el fallo", func() bool { return !listening(port) })
	if l.Running(port) || len(l.Kept()) != 0 || l.LogPath(port) != "" {
		t.Errorf("tras el fallo el puerto no debe quedar registrado: running=%v kept=%v log=%q",
			l.Running(port), l.Kept(), l.LogPath(port))
	}
	if _, ok := l.SpecOf(port); ok {
		t.Error("tras el fallo SpecOf() debe devolver false")
	}
}
