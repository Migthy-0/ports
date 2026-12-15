package ui

import (
	"strings"
	"testing"

	"openports/internal/ports"
)

func TestMantenerRowIsFifthAndToggles(t *testing.T) {
	m := openForm(t, 110)
	if !strings.Contains(m.View(), "mantener") || !strings.Contains(m.View(), "[ ] seguir vivo al cerrar la TUI") {
		t.Fatalf("faltó la casilla desmarcada:\n%s", m.View())
	}
	m, _ = press(m, "tab", "tab", "tab", "tab")
	if m.form.focus != rowKeep {
		t.Fatalf("el quinto foco debía ser mantener, es %d", m.form.focus)
	}
	m, _ = press(m, " ")
	if !strings.Contains(m.View(), "[x] seguir vivo al cerrar la TUI") {
		t.Errorf("espacio debía marcar la casilla:\n%s", m.View())
	}
	m, _ = press(m, "x")
	if strings.Contains(m.View(), "[x]") {
		t.Errorf("x debía desmarcar la casilla")
	}
	m, _ = press(m, "x")
	if !strings.Contains(m.View(), "[x]") {
		t.Errorf("x debía marcar la casilla")
	}
	m, _ = press(m, "tab")
	if m.form.focus != rowTemplate {
		t.Errorf("tab desde mantener debía volver a plantilla")
	}
}

func TestSpaceAndXDoNotToggleOutsideKeepRow(t *testing.T) {
	m := openForm(t, 110)
	m, _ = press(m, "tab", "tab", "tab", "x")
	if m.form.keep {
		t.Errorf("x escrito en comando no debe marcar la casilla")
	}
	if !strings.Contains(m.form.command.Value(), "x") {
		t.Errorf("x debía escribirse en el comando")
	}
}

func TestPreviewMentionsLogOnlyWhenChecked(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", homeDir()+"/.cache")
	m := openForm(t, 130)
	if strings.Contains(m.View(), "log:") {
		t.Errorf("sin marcar no debe mencionar el log:\n%s", m.View())
	}
	m, _ = press(m, "tab", "tab", "tab", "tab", " ")
	v := m.View()
	if !strings.Contains(v, "seguirá vivo al cerrar") || !strings.Contains(v, "log: ~/.cache/puertos/port-8080.log") {
		t.Errorf("marcada debía mencionar el log con ~:\n%s", v)
	}
	assertFormFits(t, m, 130)
}

func TestKeepFormFitsWidths(t *testing.T) {
	for _, w := range []int{46, 50, 56, 70, 90, 130} {
		m := openForm(t, w)
		m, _ = press(m, "tab", "tab", "tab", "tab", " ")
		assertFormFits(t, m, w)
		if !strings.Contains(m.View(), "Espacio") && w >= 90 {
			t.Errorf("ancho %d: el pie debía mencionar Espacio", w)
		}
	}
}

func TestFormFooterText(t *testing.T) {
	m := openForm(t, 130)
	want := "Tab: siguiente  ·  ←→: plantilla  ·  Espacio: mantener  ·  Enter: levantar  ·  Esc: cancelar"
	if !strings.Contains(m.View(), want) {
		t.Errorf("pie incorrecto:\n%s", m.View())
	}
}

func TestEnterLaunchesFromKeepRow(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, itoa(freePort(t)))
	m = setRow(m, 2, t.TempDir())
	m = setRow(m, 3, "sleep 30")
	m, _ = press(m, "tab", "tab", "tab", "tab")
	m, cmd := press(m, "enter")
	if cmd == nil || !strings.Contains(m.View(), "levantando…") {
		t.Errorf("enter en mantener debía levantar")
	}
}

func TestQuedaTagAndLegendOnlyForKept(t *testing.T) {
	p := ports.Port{Port: 8080, Protocol: "tcp", PID: 1, Process: "python3", Launched: true, Kept: true}
	row := dataRow(p, false, tagNone, 90)
	if !strings.Contains(row, "queda") || strings.Contains(row, "aquí") {
		t.Errorf("un puerto mantenido lleva queda y no aquí: %q", row)
	}
	p.Kept = false
	if row := dataRow(p, false, tagNone, 90); strings.Contains(row, "queda") || !strings.Contains(row, "aquí") {
		t.Errorf("uno no mantenido lleva aquí y no queda: %q", row)
	}

	m := New()
	m.tab = tabAll
	m.all = []ports.Port{{Port: 8080, Protocol: "tcp", PID: 1, Process: "python3", Launched: true, Kept: true}}
	v := m.View()
	if !strings.Contains(v, "queda") || !strings.Contains(v, "levantado desde puertos, sigue vivo al salir") {
		t.Errorf("faltó la leyenda de queda:\n%s", v)
	}
	if strings.Contains(v, "se cierra al salir") {
		t.Errorf("no debía explicar aquí sin puertos aquí:\n%s", v)
	}
	m.all[0].Kept, m.all[0].Launched = false, true
	if strings.Contains(m.View(), "sigue vivo al salir") {
		t.Errorf("la leyenda queda no debía aparecer sin puertos mantenidos")
	}
}

func TestSuccessNoticeShownThenClearedOnKey(t *testing.T) {
	m := openForm(t, 110)
	m, _ = feed(m, launchResultMsg{port: 8099})
	v := m.View()
	if !strings.Contains(v, "levantado en :8099") {
		t.Fatalf("faltó el aviso:\n%s", v)
	}
	if strings.Contains(v, "sigue vivo al cerrar") {
		t.Errorf("sin Keep no debe decir que sigue vivo:\n%s", v)
	}
	m, _ = press(m, "j")
	if strings.Contains(m.View(), "levantado en :8099") {
		t.Errorf("el aviso debía desaparecer con la siguiente tecla")
	}
}

func TestSuccessNoticeForKeptMentionsLog(t *testing.T) {
	m := openForm(t, 130)
	m, _ = feed(m, launchResultMsg{port: 8099, keep: true})
	v := m.View()
	if !strings.Contains(v, "levantado en :8099") || !strings.Contains(v, "sigue vivo al cerrar") || !strings.Contains(v, "port-8099.log") {
		t.Errorf("faltó el aviso con el log:\n%s", v)
	}
}

func TestKeptSummaryEmptyWithoutKept(t *testing.T) {
	if got := New().KeptSummary(); len(got) != 0 {
		t.Errorf("KeptSummary() = %v, esperaba vacío", got)
	}
}
