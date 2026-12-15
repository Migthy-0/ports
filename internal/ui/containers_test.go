package ui

import (
	"strings"
	"testing"
	"time"

	"openports/internal/ports"
)

func containerPort() ports.Port {
	return ports.Port{
		Port: 8096, Protocol: "tcp", PID: 77, Process: "rootlessport",
		Container: "pt-e2e", Image: "nginx:latest", ContainerCLI: "podman",
		IsDev: true, IsMine: true,
	}
}

func viewWith(list []ports.Port, width int) Model {
	m := New()
	m.tab = tabAll
	m.all = list
	m.lastRefresh = time.Now()
	m.width, m.height = width, 36
	return m
}

func TestContainerRowShowsNameAndImage(t *testing.T) {
	row := dataRow(containerPort(), false, tagNone, 110)
	for _, want := range []string{"pt-e2e", "imagen: nginx:latest", "podman"} {
		if !strings.Contains(row, want) {
			t.Errorf("la fila no contiene %q: %q", want, row)
		}
	}
	if strings.Contains(row, "rootlessport") {
		t.Errorf("la fila no debe mostrar el proxy: %q", row)
	}
}

func TestContainerGroupHeaderAndContiguity(t *testing.T) {
	list := []ports.Port{
		containerPort(),
		{Port: 4321, Protocol: "tcp", PID: 10, Process: "node", Cwd: "/home/x/blog", IsDev: true},
		{Port: 8097, Protocol: "tcp", PID: 78, Container: "b", Image: "i", ContainerCLI: "docker", IsDev: true},
		{Port: 5000, Protocol: "tcp", PID: 11, Process: "py", Cwd: "/home/x/api"},
	}
	m := viewWith(list, 110)
	v := m.View()
	if !strings.Contains(v, "▸ contenedores") {
		t.Fatalf("falta el grupo contenedores:\n%s", v)
	}
	if strings.Count(v, "▸ contenedores") != 1 {
		t.Errorf("el grupo debe ser uno solo:\n%s", v)
	}
	seen, closed := false, false
	for _, p := range m.visible() {
		if p.Container != "" {
			if closed {
				t.Fatalf("los contenedores no son contiguos: %+v", m.visible())
			}
			seen = true
		} else if seen {
			closed = true
		}
	}
	if strings.Contains(groupHeader(containerPort(), 1, 100), "/") {
		t.Error("el encabezado de contenedores no lleva ruta")
	}
}

func TestContainerLegendOnlyWhenVisible(t *testing.T) {
	m := viewWith([]ports.Port{containerPort()}, 130)
	v := m.View()
	if !strings.Contains(v, "podman contenedor, Enter lo detiene con podman stop") {
		t.Errorf("falta la leyenda del contenedor:\n%s", v)
	}
	if strings.Contains(v, "docker contenedor") {
		t.Errorf("no debe explicar docker sin contenedores docker:\n%s", v)
	}
	m.all = sample()
	if strings.Contains(m.View(), "contenedor, Enter") {
		t.Errorf("sin contenedores no debe haber leyenda de contenedor")
	}
}

func TestEnterOnContainerOpensContainerConfirm(t *testing.T) {
	m := viewWith([]ports.Port{containerPort()}, 100)
	m, _ = press(m, "enter")
	if m.screen != viewConfirm {
		t.Fatal("Enter no abrió la confirmación")
	}
	v := m.View()
	for _, want := range []string{
		"¿Detener este contenedor?", "pt-e2e", "nginx:latest", "8096",
		"podman stop pt-e2e",
		"se detiene con podman stop; el contenedor se apaga con calma",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("la confirmación no contiene %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "¿Matar este proceso?") || strings.Contains(v, "SIGTERM") {
		t.Errorf("no debe mostrar la confirmación de matar:\n%s", v)
	}
}

func TestEnterOnContainerWithoutPIDStillWorks(t *testing.T) {
	p := containerPort()
	p.PID = 0
	m := viewWith([]ports.Port{p}, 100)
	m, _ = press(m, "enter")
	if m.screen != viewConfirm {
		t.Error("un contenedor sin PID legible debe poder detenerse")
	}
}

func TestNormalPortKeepsKillFlow(t *testing.T) {
	m := viewWith([]ports.Port{{Port: 4321, Protocol: "tcp", PID: 1, Process: "node", IsMine: true}}, 100)
	m, _ = press(m, "enter")
	v := m.View()
	if !strings.Contains(v, "¿Matar este proceso?") || !strings.Contains(v, "SIGTERM") {
		t.Fatalf("un puerto normal debe abrir la confirmación de matar:\n%s", v)
	}
	m, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("y no devolvió comando")
	}
	msg, ok := cmd().(killResultMsg)
	if !ok {
		t.Fatalf("y debe lanzar el flujo de matar, obtuve %T", cmd())
	}
	if msg.err == nil || !strings.Contains(msg.err.Error(), "PID 1 no es válido") {
		t.Errorf("Kill(1) debía fallar por PID inválido: %v", msg.err)
	}
	m, _ = feed(m, msg)
	if !strings.Contains(m.errMsg, "no se pudo matar:") {
		t.Errorf("errMsg = %q", m.errMsg)
	}
}

func TestContainerStopFailureShowsRealError(t *testing.T) {
	m := viewWith([]ports.Port{containerPort()}, 100)
	m, cmd := feed(m, containerStopMsg{err: errString("podman stop pt-e2e falló: boom")})
	if !strings.Contains(m.errMsg, "no se pudo detener el contenedor:") || !strings.Contains(m.errMsg, "boom") {
		t.Errorf("errMsg = %q", m.errMsg)
	}
	if cmd == nil {
		t.Error("tras detener debe recargarse la lista")
	}
	m, _ = feed(m, containerStopMsg{})
	if m.errMsg != "" {
		t.Errorf("tras un éxito no debe quedar error: %q", m.errMsg)
	}
}

func TestContainerNoteLineOnlyWhenSet(t *testing.T) {
	m := viewWith(sample(), 110)
	if strings.Contains(m.View(), "contenedores :") {
		t.Error("sin nota no debe haber línea de contenedores")
	}
	base := len(strings.Split(m.View(), "\n"))
	m.containerNote = "docker no disponible: permission denied"
	v := m.View()
	if !strings.Contains(v, "contenedores : docker no disponible: permission denied") {
		t.Errorf("falta la nota:\n%s", v)
	}
	if got := len(strings.Split(v, "\n")); got != base+1 {
		t.Errorf("la nota debe sumar exactamente una línea: %d vs %d", got, base)
	}
	m.height = 20
	noNote := viewWith(sample(), 110)
	noNote.height = 20
	if m.listBudget() != noNote.listBudget()-1 {
		t.Errorf("listBudget no descuenta la nota: %d vs %d", m.listBudget(), noNote.listBudget())
	}
}

func TestContainerLayoutFitsWidths(t *testing.T) {
	long := containerPort()
	long.Container = "un-nombre-de-contenedor-larguisimo"
	long.Image = "registry.example.com/org/una-imagen-muy-larga:1.2.3"
	for _, width := range []int{46, 50, 56, 70, 90, 130} {
		m := viewWith([]ports.Port{long, sample()[0]}, width)
		m.containerNote = "docker no disponible: permission denied while trying to connect to the Docker daemon socket"
		want := m.boxWidth()
		for i, line := range strings.Split(m.View(), "\n") {
			if w := visibleWidth(line); w > width {
				t.Errorf("ancho %d: la línea %d mide %d", width, i, w)
			}
			trimmed := strings.TrimLeft(line, " ")
			if strings.HasPrefix(trimmed, "╭") || strings.HasPrefix(trimmed, "│") || strings.HasPrefix(trimmed, "╰") {
				if got := visibleWidth(trimmed); got != want {
					t.Errorf("ancho %d: línea %d de la caja mide %d, esperaba %d", width, i, got, want)
				}
			}
		}
		m, _ = press(m, "enter")
		for i, line := range strings.Split(m.View(), "\n") {
			if w := visibleWidth(line); w > width {
				t.Errorf("ancho %d: confirmación línea %d mide %d", width, i, w)
			}
		}
	}
}
