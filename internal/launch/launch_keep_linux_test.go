//go:build linux

package launch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// keepCommand prints a marker and then serves, so the log has real content.
func keepCommand(t *testing.T) string {
	return "echo hola-log; " + helperCommand(t, "")
}

func TestKeptProcessSurvivesStopAllAndStopClosesIt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	port := freePort(t)
	t.Cleanup(func() { l.Stop(port) })
	spec := Spec{Port: port, Dir: t.TempDir(), Command: keepCommand(t), Keep: true}

	if err := l.Start(spec); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	l.StopAll()
	l.StopAll() // safe twice
	if !listening(port) {
		t.Fatal("el proceso mantenido debía seguir escuchando tras StopAll()")
	}
	if !l.Running(port) {
		t.Error("Running() debe seguir siendo true para un puerto mantenido")
	}
	if got := l.Kept(); len(got) != 1 || got[0] != port {
		t.Errorf("Kept() = %v, esperaba [%d]", got, port)
	}
	path := l.LogPath(port)
	if path == "" || path != LogFile(port) {
		t.Fatalf("LogPath() = %q, esperaba %q", path, LogFile(port))
	}
	waitUntil(t, "el log tiene la salida", func() bool {
		b, _ := os.ReadFile(path)
		return strings.Contains(string(b), "hola-log")
	})
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("el log debía tener permisos 0600: %v %v", info, err)
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("la carpeta del log debía ser 0700: %v %v", info, err)
	}

	l.Stop(port)
	waitUntil(t, "Stop cierra el puerto", func() bool { return !listening(port) })
	if l.Running(port) || len(l.Kept()) != 0 || l.LogPath(port) != "" {
		t.Error("tras Stop() el puerto no debe quedar registrado")
	}
}

func TestStopStopsANonKeptProcess(t *testing.T) {
	l := New()
	port := freePort(t)
	spec := Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, "")}
	if err := l.Start(spec); err != nil {
		t.Fatal(err)
	}
	l.Stop(port)
	waitUntil(t, "el puerto se cierra", func() bool { return !listening(port) })
	if l.Running(port) {
		t.Error("Running() sigue true tras Stop()")
	}
}

func TestStopAllStillKillsNonKeptNextToKept(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	kept, plain := freePort(t), freePort(t)
	t.Cleanup(func() { l.Stop(kept) })
	cmd := helperCommand(t, "")
	if err := l.Start(Spec{Port: kept, Dir: t.TempDir(), Command: cmd, Keep: true}); err != nil {
		t.Fatal(err)
	}
	if err := l.Start(Spec{Port: plain, Dir: t.TempDir(), Command: cmd}); err != nil {
		t.Fatal(err)
	}
	l.StopAll()
	waitUntil(t, "el no mantenido muere", func() bool { return !listening(plain) })
	if !listening(kept) {
		t.Error("el mantenido debía seguir vivo")
	}
	if l.Running(plain) || !l.Running(kept) {
		t.Errorf("registro incorrecto: plain=%v kept=%v", l.Running(plain), l.Running(kept))
	}
}

func TestKeptEarlyExitReportsLogTail(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	spec := Spec{Port: freePort(t), Dir: t.TempDir(), Command: "echo boom; exit 3", Keep: true}
	err := l.Start(spec)
	if err == nil || !strings.Contains(err.Error(), "boom") || !strings.Contains(err.Error(), "código 3") {
		t.Fatalf("Start() = %v, esperaba el error con boom y código 3", err)
	}
	if l.Running(spec.Port) {
		t.Error("un comando que murió no debe quedar registrado")
	}
}

func TestKeptTimeoutStopsTheProcessAndReportsLog(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	l := New()
	l.StartTimeout = 600 * time.Millisecond
	spec := Spec{Port: freePort(t), Dir: t.TempDir(), Command: "echo esperando; sleep 30", Keep: true}
	err := l.Start(spec)
	if err == nil || !strings.Contains(err.Error(), "escuchando") || !strings.Contains(err.Error(), "esperando") {
		t.Fatalf("Start() = %v, esperaba timeout con el log", err)
	}
	if l.Running(spec.Port) {
		t.Error("tras el timeout no debe quedar registrado")
	}
}

func TestNonKeptHasNoLogPath(t *testing.T) {
	l := New()
	port := freePort(t)
	defer l.StopAll()
	if err := l.Start(Spec{Port: port, Dir: t.TempDir(), Command: helperCommand(t, "")}); err != nil {
		t.Fatal(err)
	}
	if got := l.LogPath(port); got != "" {
		t.Errorf("LogPath() = %q, esperaba vacío", got)
	}
	if len(l.Kept()) != 0 {
		t.Errorf("Kept() = %v, esperaba vacío", l.Kept())
	}
}
