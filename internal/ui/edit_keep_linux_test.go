//go:build linux

package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"openports/internal/launch"
	"openports/internal/ports"
)

func TestEditKeepFlipsARealLaunchedProcessEndToEnd(t *testing.T) {
	cache, err := os.MkdirTemp("", "k")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(cache) })
	t.Setenv("XDG_CACHE_HOME", cache)

	m, port := launchPython(t)
	t.Cleanup(func() { m.launcher.Stop(port) })
	m.tab = tabAll
	m, _ = feed(m, portsLoadedMsg{list: []ports.Port{{Port: port, Protocol: "tcp", PID: 1, Process: "python3"}}})

	m, _ = press(m, "e")
	if m.screen == viewList {
		t.Fatalf("e no abrió la confirmación:\n%s", m.View())
	}
	if v := m.View(); !strings.Contains(v, "ahora: se cierra con la app → nuevo: sigue vivo al salir") ||
		!strings.Contains(v, "se reiniciará") {
		t.Fatalf("faltó la confirmación del reinicio:\n%s", v)
	}

	m, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("y debía devolver un comando")
	}
	msg := cmd()
	m, reload := feed(m, msg)
	if reload == nil {
		t.Error("tras cambiar el modo debía recargar los puertos")
	}
	if m.errMsg != "" {
		t.Fatalf("errMsg = %q", m.errMsg)
	}
	if got := m.launcher.Kept(); len(got) != 1 || got[0] != port {
		t.Errorf("Kept() = %v, esperaba [%d]", got, port)
	}
	if !m.launcher.Running(port) {
		t.Error("Running() debe ser true tras el reinicio")
	}
	if path := m.launcher.LogPath(port); path == "" || path != launch.LogFile(port) {
		t.Errorf("LogPath() = %q, esperaba %q", path, launch.LogFile(port))
	}
	if !strings.Contains(m.notice, "ahora sigue vivo al salir") ||
		!strings.Contains(m.notice, "port-"+itoa(port)+".log") {
		t.Errorf("aviso = %q", m.notice)
	}

	// Reload with the kept state and flip it back to closing with the app.
	m, _ = feed(m, portsLoadedMsg{list: []ports.Port{{Port: port, Protocol: "tcp", PID: 1, Process: "python3"}}})
	m, _ = press(m, "e")
	if v := m.View(); !strings.Contains(v, "ahora: sigue vivo al salir → nuevo: se cierra con la app") {
		t.Fatalf("faltó la dirección inversa:\n%s", v)
	}
	m, cmd = press(m, "y")
	if cmd == nil {
		t.Fatal("y debía devolver un comando")
	}
	msg = cmd()
	m, reload = feed(m, msg)
	if reload == nil {
		t.Error("tras cambiar el modo debía recargar los puertos")
	}
	if m.errMsg != "" {
		t.Fatalf("errMsg = %q", m.errMsg)
	}
	if got := m.launcher.Kept(); len(got) != 0 {
		t.Errorf("Kept() = %v, esperaba vacío", got)
	}
	if m.launcher.LogPath(port) != "" {
		t.Errorf("LogPath() = %q, esperaba vacío", m.launcher.LogPath(port))
	}
	if !strings.Contains(m.notice, "ahora se cierra con la app") {
		t.Errorf("aviso = %q", m.notice)
	}

	m.Shutdown()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && m.launcher.Running(port) {
		time.Sleep(25 * time.Millisecond)
	}
	if m.launcher.Running(port) {
		t.Error("tras cerrar el puerto ya no mantenido debía quedar cerrado")
	}
}
