//go:build linux

package ui

import (
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"openports/internal/ports"
)

func TestEarlyExitShowsRealError(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, itoa(freePort(t)))
	m = setRow(m, 2, t.TempDir())
	m = setRow(m, 3, "echo boom; exit 3")
	m, cmd := press(m, "enter")
	m, _ = run(t, m, cmd)
	v := m.View()
	if !strings.Contains(v, "Levantar un puerto") || !strings.Contains(v, "boom") || !strings.Contains(v, "código 3") {
		t.Errorf("faltó el error real:\n%s", v)
	}
	if strings.Contains(v, "levantando…") {
		t.Errorf("no debía seguir mostrando levantando…")
	}
}

func launchPython(t *testing.T) (Model, int) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 no está instalado")
	}
	port := freePort(t)
	m := openForm(t, 110)
	m = setRow(m, 1, itoa(port))
	m = setRow(m, 2, t.TempDir())
	m = setRow(m, 3, "python3 -m http.server {port}")
	m, cmd := press(m, "enter")
	m, next := run(t, m, cmd)
	if strings.Contains(m.View(), "Levantar un puerto") || next == nil {
		t.Fatalf("el lanzamiento debía terminar bien:\n%s", m.View())
	}
	return m, port
}

func TestLaunchedPortIsTaggedAfterReload(t *testing.T) {
	m, port := launchPython(t)
	m.tab = tabAll
	m, _ = feed(m, portsLoadedMsg{list: []ports.Port{{Port: port, Protocol: "tcp", PID: 1, Process: "python3"}}})
	v := m.View()
	if !strings.Contains(v, "aquí") || !strings.Contains(v, "levantado desde puertos, se cierra al salir") {
		t.Errorf("el puerto levantado debía marcarse:\n%s", v)
	}
}

func TestQAndCtrlCOnListStopLaunchedProcesses(t *testing.T) {
	for _, k := range []string{"q", "ctrl+c"} {
		m, port := launchPython(t)
		_, cmd := press(m, k)
		if !quits(cmd) {
			t.Errorf("%s debía cerrar", k)
		}
		time.Sleep(200 * time.Millisecond)
		if c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", itoa(port)), 300*time.Millisecond); err == nil {
			c.Close()
			t.Errorf("%s: el puerto %d seguía abierto tras salir", k, port)
		}
	}
}

func launchKept(t *testing.T) (Model, int) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 no está instalado")
	}
	cache, err := os.MkdirTemp("", "k") // short path: the notice must fit the screen
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(cache) })
	t.Setenv("XDG_CACHE_HOME", cache)
	port := freePort(t)
	m := openForm(t, 130)
	t.Cleanup(func() { m.launcher.Stop(port) })
	m = setRow(m, 1, itoa(port))
	m = setRow(m, 2, t.TempDir())
	m = setRow(m, 3, "python3 -m http.server {port}")
	m, _ = press(m, "tab", "tab", "tab", "tab", " ")
	m, cmd := press(m, "enter")
	m, _ = run(t, m, cmd)
	if strings.Contains(m.View(), "Levantar un puerto") {
		t.Fatalf("el lanzamiento debía terminar bien:\n%s", m.View())
	}
	return m, port
}

func TestLaunchWithCheckboxKeepsProcessAfterQuit(t *testing.T) {
	m, port := launchKept(t)
	v := m.View()
	if !strings.Contains(v, "levantado en :"+itoa(port)) || !strings.Contains(v, "port-"+itoa(port)+".log") {
		t.Errorf("faltó el aviso del log:\n%s", v)
	}
	_, cmd := press(m, "q")
	if !quits(cmd) {
		t.Fatal("q debía cerrar")
	}
	time.Sleep(200 * time.Millisecond)
	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", itoa(port)), 300*time.Millisecond)
	if err != nil {
		t.Fatalf("el puerto mantenido debía seguir abierto: %v", err)
	}
	c.Close()

	sum := m.KeptSummary()
	if len(sum) != 1 || !strings.Contains(sum[0], "sigue vivo: :"+itoa(port)) || !strings.Contains(sum[0], "(log: ") || !strings.Contains(sum[0], "port-"+itoa(port)+".log") {
		t.Errorf("KeptSummary() = %q", sum)
	}

	m, _ = feed(m, portsLoadedMsg{list: []ports.Port{{Port: port, Protocol: "tcp", PID: 1, Process: "python3"}}})
	m.tab = tabAll
	if v := m.View(); !strings.Contains(v, "queda") {
		t.Errorf("el puerto mantenido debía llevar queda:\n%s", v)
	}
}
