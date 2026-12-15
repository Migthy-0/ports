package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/ports"
	"openports/internal/version"
)

func sample() []ports.Port {
	return []ports.Port{
		{Port: 4321, Protocol: "tcp", PID: 10, Process: "node", Cwd: "/home/migthy/proyectos/blog", IsDev: true, IsMine: true},
		{Port: 1433, Protocol: "tcp", PID: 20, Process: "pasta", Cwd: "/home/migthy/.local/share/containers", IsDev: true, IsMine: true, Risk: ports.RiskInfra, RiskReason: "infraestructura de contenedores"},
		{Port: 22, Protocol: "tcp", PID: 30, Process: "sshd", Cwd: "/usr/lib", IsSystem: true, Risk: ports.RiskCritical, RiskReason: "servicio del sistema", Unit: "sshd.service"},
		{Port: 631, Protocol: "tcp", Risk: ports.RiskCritical, RiskReason: "proceso de root; no puedo inspeccionarlo"},
	}
}

func TestVisibleFiltersByQuery(t *testing.T) {
	m := New()
	m.all = sample()

	m.filter.SetValue("4321")
	if got := m.visible(); len(got) != 1 || got[0].Port != 4321 {
		t.Fatalf("filtro por puerto: esperaba solo 4321, obtuve %+v", got)
	}

	m.filter.SetValue("pasta")
	if got := m.visible(); len(got) != 1 || got[0].Process != "pasta" {
		t.Fatalf("filtro por proceso: esperaba solo pasta, obtuve %+v", got)
	}

	m.filter.SetValue("blog")
	if got := m.visible(); len(got) != 1 || got[0].Port != 4321 {
		t.Fatalf("filtro por carpeta: esperaba solo 4321, obtuve %+v", got)
	}
}

func TestVisibleDevOnly(t *testing.T) {
	m := New()
	m.all = sample()
	m.tab = tabDev
	got := m.visible()
	if len(got) != 2 {
		t.Fatalf("pestaña desarrollo: esperaba 2, obtuve %d", len(got))
	}
	for _, p := range got {
		if !p.IsDev {
			t.Errorf("la pestaña desarrollo incluyó un puerto no-dev: %+v", p)
		}
	}
}

func TestTabsFilterByRisk(t *testing.T) {
	m := New()
	m.all = sample()

	m.tab = tabCritical
	for _, p := range m.visible() {
		if p.Risk != ports.RiskCritical {
			t.Errorf("pestaña críticos incluyó %+v", p)
		}
	}
	if got := len(m.visible()); got != 2 {
		t.Errorf("pestaña críticos: esperaba 2, obtuve %d", got)
	}

	m.tab = tabInfra
	if got := len(m.visible()); got != 1 {
		t.Errorf("pestaña infra: esperaba 1, obtuve %d", got)
	}

	// Counts ignore the text filter so the tab bar stays stable.
	m.filter.SetValue("4321")
	if got := m.tabCount(tabAll); got != 4 {
		t.Errorf("tabCount(todos) = %d, esperaba 4", got)
	}
}

func TestViewRenders(t *testing.T) {
	m := New()
	m.tab = tabAll
	m.all = sample()
	m.lastRefresh = time.Now()

	out := m.View()
	for _, want := range []string{"4321", "node", "sshd", "dev", "último refresco", "PUERTO", "crítico", "infra"} {
		if !strings.Contains(out, want) {
			t.Errorf("View() no contiene %q", want)
		}
	}

	m.screen = viewConfirm
	m.confirmPort = sample()[0]
	confirm := m.View()
	if !strings.Contains(confirm, "¿Matar este proceso?") {
		t.Error("confirmView() no muestra el título")
	}
	if !strings.Contains(confirm, "node") {
		t.Error("confirmView() no muestra el proceso")
	}

	// A critical service must warn about the real consequence.
	m.confirmPort = sample()[2]
	if crit := m.View(); !strings.Contains(crit, "podrías tumbar la red") {
		t.Error("confirmView() no advierte del riesgo crítico")
	}
	if crit := m.View(); !strings.Contains(crit, "sshd.service") {
		t.Error("confirmView() no muestra la unidad de systemd")
	}
}

func TestVisibleGroupsContiguous(t *testing.T) {
	m := New()
	m.tab = tabAll
	m.all = []ports.Port{
		{Port: 9000, Protocol: "tcp", Cwd: "/tmp/a", Process: "a1"},
		{Port: 100, Protocol: "tcp", Cwd: "/tmp/b", Process: "b1"},
		{Port: 1000, Protocol: "tcp", Cwd: "/tmp/a", Process: "a2"},
		{Port: 5555, Protocol: "tcp", Cwd: homeDir(), Process: "home"},
		{Port: 6666, Protocol: "tcp", Cwd: "", Process: "nocwd"},
	}

	got := m.visible()
	var groups []string
	for _, p := range got {
		groups = append(groups, groupKey(p))
	}

	want := []string{"/tmp/a", "/tmp/a", "/tmp/b", "", ""}
	if strings.Join(groups, ",") != strings.Join(want, ",") {
		t.Fatalf("orden de grupos = %v, esperaba %v", groups, want)
	}
}

func TestTruncateAndPad(t *testing.T) {
	// ANSI escapes must not count as visible columns.
	styled := "\x1b[38;5;141mhello\x1b[0m"
	if w := visibleWidth(styled); w != 5 {
		t.Fatalf("visibleWidth = %d, esperaba 5", w)
	}

	if got := visibleWidth(truncate("abcdefghij", 5)); got != 5 {
		t.Errorf("truncate(10→5) mide %d, esperaba 5", got)
	}
	if got := visibleWidth(padRight("hi", 6)); got != 6 {
		t.Errorf("padRight mide %d, esperaba 6", got)
	}
	if got := visibleWidth(padLeft("hi", 6)); got != 6 {
		t.Errorf("padLeft mide %d, esperaba 6", got)
	}

	// Wide characters take two columns.
	if got := visibleWidth("日本語"); got != 6 {
		t.Errorf("visibleWidth(日本語) = %d, esperaba 6", got)
	}
}

func TestFrameFitsTerminalWidth(t *testing.T) {
	m := New()
	m.tab = tabAll
	m.all = sample()
	m.lastRefresh = time.Now()
	m.width = 80
	m.height = 30

	// Every box line must be exactly the box width (after the indent): a
	// shorter line breaks the right border, a longer one clips it. No line may
	// ever be wider than the terminal.
	want := m.boxWidth()
	boxLines := 0
	for i, line := range strings.Split(m.View(), "\n") {
		if w := visibleWidth(line); w > m.width {
			t.Errorf("línea %d mide %d columnas, la terminal mide %d", i, w, m.width)
		}
		trimmed := strings.TrimLeft(line, " ")
		if strings.HasPrefix(trimmed, "╭") || strings.HasPrefix(trimmed, "│") || strings.HasPrefix(trimmed, "╰") {
			boxLines++
			if got := visibleWidth(trimmed); got != want {
				t.Errorf("línea %d de la caja mide %d columnas, esperaba %d", i, got, want)
			}
		}
	}
	if boxLines == 0 {
		t.Error("no se dibujó ninguna caja")
	}
	if want > 76 {
		t.Errorf("la caja mide %d en una terminal de 80: no deja margen", want)
	}
}

func TestLongCommandAndPathAreTruncated(t *testing.T) {
	long := "/usr/bin/algo --una-bandera-muy-larga --otra-bandera-mas-larga-todavia --y-otra-mas --sigue-sigue-sigue"
	m := New()
	m.tab = tabAll
	m.all = []ports.Port{{
		Port: 9999, Protocol: "tcp", PID: 42, Process: "algo",
		Command: long, Cwd: "/home/x/un/proyecto/con/un/nombre/larguisimo/y/mas/adentro", IsMine: true,
	}}
	m.lastRefresh = time.Now()

	for _, width := range []int{46, 50, 56, 70, 90, 130} {
		m.width = width
		view := m.View()

		for i, line := range strings.Split(view, "\n") {
			if w := visibleWidth(line); w > width {
				t.Errorf("ancho %d: la línea %d mide %d", width, i, w)
			}
		}
		if !strings.Contains(view, "…") {
			t.Errorf("ancho %d: no se acortó nada con puntos suspensivos", width)
		}
		if strings.Contains(view, long) {
			t.Errorf("ancho %d: el comando completo no debería caber", width)
		}
	}
}

func TestStartsOnDevTab(t *testing.T) {
	m := New()
	if m.tabIndex() != tabDev {
		t.Fatalf("la pestaña inicial es %d, esperaba desarrollo (%d)", m.tabIndex(), tabDev)
	}
}

func TestTagMatchingActiveTabIsHidden(t *testing.T) {
	// dataRow is the pure function that draws one line, so test it directly:
	// the tab bar labels ("críticos", "infra") would otherwise confuse a
	// substring check.
	dev := ports.Port{Port: 4321, Protocol: "tcp", PID: 1, Process: "node", IsDev: true, IsMine: true}
	crit := ports.Port{Port: 22, Protocol: "tcp", PID: 2, Process: "sshd", Risk: ports.RiskCritical}
	infra := ports.Port{Port: 1433, Protocol: "tcp", PID: 3, Process: "pasta", Risk: ports.RiskInfra}

	cases := []struct {
		name    string
		port    ports.Port
		hideTag tagID
		want    bool
	}{
		{"dev visible fuera de su pestaña", dev, tagNone, true},
		{"dev oculto en su pestaña", dev, tagDev, false},
		{"crítico visible fuera de su pestaña", crit, tagNone, true},
		{"crítico oculto en su pestaña", crit, tagCritical, false},
		{"infra visible fuera de su pestaña", infra, tagNone, true},
		{"infra oculto en su pestaña", infra, tagInfra, false},
		{"otra pestaña no oculta dev", dev, tagCritical, true},
	}

	labels := map[string]string{"dev": "dev", "crítico": "crítico", "infra": "infra"}
	for _, c := range cases {
		row := dataRow(c.port, false, c.hideTag, 100)
		label := ""
		switch {
		case c.port.IsDev:
			label = labels["dev"]
		case c.port.Risk == ports.RiskCritical:
			label = labels["crítico"]
		default:
			label = labels["infra"]
		}
		got := strings.Contains(row, label)
		if got != c.want {
			t.Errorf("%s: etiqueta %q visible = %v, esperaba %v", c.name, label, got, c.want)
		}
	}
}

func TestLegendExplainsOnlyVisibleTags(t *testing.T) {
	m := New()
	m.all = sample()
	m.lastRefresh = time.Now()

	// The desarrollo tab hides the dev tag, so its legend must not explain it.
	m.tab = tabDev
	if legend := m.legendLine(100); strings.Contains(legend, "desarrollo") {
		t.Errorf("la leyenda de desarrollo no debe explicar dev: %q", legend)
	} else if !strings.Contains(legend, "red de contenedores") {
		t.Errorf("la leyenda debe explicar infra: %q", legend)
	}

	// The criticos tab hides the critic tag, and none of those ports is dev or
	// infra, so there is nothing left to explain.
	m.tab = tabCritical
	if legend := m.legendLine(100); legend != "" {
		t.Errorf("en la pestaña críticos la leyenda debe quedar vacía, obtuve %q", legend)
	}

	m.tab = tabAll
	legend := m.legendLine(100)
	for _, want := range []string{"desarrollo", "red de contenedores", "servicio del sistema"} {
		if !strings.Contains(legend, want) {
			t.Errorf("la leyenda de todos debe explicar %q: %q", want, legend)
		}
	}
}

func TestTabNavigationWithArrowsAndTabKey(t *testing.T) {
	m := New()
	if m.tabIndex() != tabDev {
		t.Fatalf("arranca en %d", m.tabIndex())
	}

	m.nextTab(1)
	if m.tabIndex() != tabCritical {
		t.Errorf("→ desde desarrollo: %d, esperaba críticos", m.tabIndex())
	}
	m.nextTab(1)
	if m.tabIndex() != tabInfra {
		t.Errorf("→ desde críticos: %d, esperaba infra", m.tabIndex())
	}
	m.nextTab(1)
	if m.tabIndex() != tabAll {
		t.Errorf("→ desde infra debe dar la vuelta a todos, obtuve %d", m.tabIndex())
	}
	m.nextTab(-1)
	if m.tabIndex() != tabInfra {
		t.Errorf("← desde todos debe dar la vuelta a infra, obtuve %d", m.tabIndex())
	}
}

func TestArrowsSwitchTabsOnlyOutsideFilter(t *testing.T) {
	m := New()
	// With the filter focused, arrows belong to the text cursor.
	m.filterOn = true
	if next, _ := m.handleKey(tea.KeyMsg{Type: tea.KeyRight}); next.(Model).tabIndex() != tabDev {
		t.Error("con el buscador activo, → no debe cambiar de pestaña")
	}
	// Outside the filter they switch tabs.
	m.filterOn = false
	if next, _ := m.handleKey(tea.KeyMsg{Type: tea.KeyRight}); next.(Model).tabIndex() != tabCritical {
		t.Error("→ debe cambiar de pestaña")
	}
}

func TestPartialResultKeepsTheList(t *testing.T) {
	m := New()
	// A degraded refresh (ports came back, the process table did not) must keep
	// the rows on screen and explain the problem, not blank the view.
	next, _ := m.Update(portsLoadedMsg{
		list: sample(),
		err:  errors.New("no se pudo leer la tabla de procesos"),
	})
	got := next.(Model)
	if len(got.all) != len(sample()) {
		t.Errorf("se perdieron los puertos: %d", len(got.all))
	}
	if got.errMsg == "" {
		t.Error("falta el mensaje de error")
	}
	if got.lastRefresh.IsZero() {
		t.Error("el reloj de refresco no se actualizó")
	}
}

func TestViewShowsVersion(t *testing.T) {
	m := New()
	m.all = sample()
	m.lastRefresh = time.Now()
	m.width = 100

	if !strings.Contains(m.View(), version.String()) {
		t.Errorf("la pantalla no muestra la versión %q", version.String())
	}
}

func TestTitleBarShowsProductNameInBothLanguages(t *testing.T) {
	want := "ports " + version.String()
	for _, lang := range []string{"en", "es"} {
		t.Run(lang, func(t *testing.T) {
			if lang == "en" {
				useEnglish(t)
			}
			m := New()
			m.all = sample()
			m.lastRefresh = time.Now()
			m.width = 120
			first := ""
			for _, l := range strings.Split(m.View(), "\n") {
				if strings.Contains(l, version.String()) {
					first = l
					break
				}
			}
			if !strings.Contains(first, want) {
				t.Errorf("la barra de título no muestra %q: %q", want, first)
			}
			if strings.Contains(strings.ToLower(first), "puertos") {
				t.Errorf("la barra de título no debe contener 'puertos': %q", first)
			}
		})
	}
}
