package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/i18n"
	"openports/internal/ports"
)

// useEnglish switches the UI to English for one test; TestMain pins Spanish.
func useEnglish(t *testing.T) {
	t.Helper()
	i18n.Set(i18n.EN)
	t.Cleanup(func() { i18n.Set(i18n.ES) })
}

// spanishLeftovers are words that must never show up in the English UI.
var spanishLeftovers = []string{"desarrollo", "críticos", "PUERTO", "PROCESO", "filtrar", "levantar", "pestañas"}

func assertNoSpanish(t *testing.T, name, view string) {
	t.Helper()
	for _, w := range spanishLeftovers {
		if strings.Contains(view, w) {
			t.Errorf("%s: leftover Spanish word %q in:\n%s", name, w, view)
		}
	}
}

func englishList(width int) Model {
	m := New()
	m.tab = tabAll
	m.all = sample()
	m.lastRefresh = time.Now()
	m.width, m.height = width, 36
	return m
}

func pressKeys(m Model, keys ...string) Model {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "right":
			msg = tea.KeyMsg{Type: tea.KeyRight}
		case "left":
			msg = tea.KeyMsg{Type: tea.KeyLeft}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.handleKey(msg)
		m = next.(Model)
	}
	return m
}

func TestEnglishListView(t *testing.T) {
	useEnglish(t)
	m := englishList(130)
	v := m.View()
	for _, want := range []string{
		"all", "dev", "critical", "infra", "PORT", "PROCESS", "COMMAND", "PID",
		"ports", "Ports", "last refresh", "filter", "quit", "tabs", "no project",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("English list view lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "list", v)
	if strings.Contains(v, "sin proyecto") || strings.Contains(v, "último refresco") {
		t.Errorf("Spanish status or group text leaked:\n%s", v)
	}
}

func TestEnglishUnidentifiedAndContainerGroup(t *testing.T) {
	useEnglish(t)
	m := viewWith([]ports.Port{containerPort(), {Port: 631, Protocol: "tcp"}}, 110)
	v := m.View()
	for _, want := range []string{"▸ containers", "(unidentified)", "image: nginx:latest"} {
		if !strings.Contains(v, want) {
			t.Errorf("missing %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "no identificado") || strings.Contains(v, "imagen:") {
		t.Errorf("Spanish leaked:\n%s", v)
	}
}

func TestEnglishFormView(t *testing.T) {
	useEnglish(t)
	m := englishList(100)
	m.openLaunch()
	v := m.View()
	for _, want := range []string{"template", "port", "folder", "command", "keep", "will run:", "Esc"} {
		if !strings.Contains(v, want) {
			t.Errorf("English form lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "form", v)
	if strings.Contains(v, "se ejecutará") || strings.Contains(v, "plantilla") {
		t.Errorf("Spanish form text leaked:\n%s", v)
	}

	// Validation error is English too, and the busy line.
	m.form.port.SetValue("")
	next, _ := m.startLaunch()
	m = next.(Model)
	if want := i18n.T("ui.form.err.port_missing"); m.form.err != want {
		t.Errorf("form error = %q, want %q", m.form.err, want)
	}
	m.form.err = ""
	m.form.busy = true
	if v := m.View(); !strings.Contains(v, "starting…") {
		t.Errorf("busy form lacks starting…:\n%s", v)
	}
}

func TestEnglishConfirmViews(t *testing.T) {
	useEnglish(t)
	m := englishList(100)
	m.confirmPort = sample()[2] // critical sshd
	m.screen = viewConfirm
	v := m.View()
	for _, want := range []string{"Kill this process?", "process", "port", "folder", "service", "risk", "[y] kill anyway", "[n/esc] cancel", "SIGTERM"} {
		if !strings.Contains(v, want) {
			t.Errorf("English kill confirmation lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "kill confirm", v)
	for _, bad := range []string{"proceso", "riesgo", "cancelar", "Matar"} {
		if strings.Contains(v, bad) {
			t.Errorf("Spanish %q leaked in kill confirmation:\n%s", bad, v)
		}
	}

	m.confirmPort = containerPort()
	v = m.View()
	for _, want := range []string{"Stop this container?", "container", "image", "[y] yes, stop", "[n/esc] cancel", "podman stop pt-e2e"} {
		if !strings.Contains(v, want) {
			t.Errorf("English container confirmation lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "container confirm", v)
	for _, bad := range []string{"contenedor", "imagen", "cancelar", "Detener"} {
		if strings.Contains(v, bad) {
			t.Errorf("Spanish %q leaked in container confirmation:\n%s", bad, v)
		}
	}
}

func TestEnglishTabSwitching(t *testing.T) {
	useEnglish(t)
	m := New()
	m.all = sample()
	m = pressKeys(m, "1")
	if m.tabIndex() != tabAll {
		t.Errorf("1 -> tab %d", m.tabIndex())
	}
	m = pressKeys(m, "3")
	if m.tabIndex() != tabCritical {
		t.Errorf("3 -> tab %d", m.tabIndex())
	}
	m = pressKeys(m, "4")
	if m.tabIndex() != tabInfra {
		t.Errorf("4 -> tab %d", m.tabIndex())
	}
	m = pressKeys(m, "right")
	if m.tabIndex() != tabAll {
		t.Errorf("right from infra -> tab %d", m.tabIndex())
	}
	m = pressKeys(m, "left")
	if m.tabIndex() != tabInfra {
		t.Errorf("left from all -> tab %d", m.tabIndex())
	}
	m = pressKeys(m, "d")
	if m.tabIndex() != tabDev {
		t.Errorf("d -> tab %d", m.tabIndex())
	}
	if n := len(m.visible()); n != 2 {
		t.Errorf("dev tab shows %d ports, want 2", n)
	}
	m = pressKeys(m, "3")
	if n := len(m.visible()); n != 2 {
		t.Errorf("critical tab shows %d ports, want 2", n)
	}
}

func TestEnglishHideTagAndLegend(t *testing.T) {
	useEnglish(t)
	dev := ports.Port{Port: 4321, Protocol: "tcp", PID: 1, Process: "node", IsDev: true, IsMine: true}
	crit := ports.Port{Port: 22, Protocol: "tcp", PID: 2, Process: "sshd", Risk: ports.RiskCritical}

	m := New()
	m.all = sample()
	m.tab = tabDev
	if row := dataRow(dev, false, m.hideTag(), 100); strings.Contains(row, "dev") {
		t.Errorf("dev tag shown inside the dev tab: %q", row)
	}
	m.tab = tabAll
	if row := dataRow(dev, false, m.hideTag(), 100); !strings.Contains(row, "dev") {
		t.Errorf("dev tag missing outside the dev tab: %q", row)
	}
	m.tab = tabCritical
	if row := dataRow(crit, false, m.hideTag(), 100); strings.Contains(row, "critical") {
		t.Errorf("critical tag shown inside the critical tab: %q", row)
	}
	m.tab = tabDev
	if row := dataRow(crit, false, m.hideTag(), 100); !strings.Contains(row, "critical") {
		t.Errorf("critical tag missing outside its tab: %q", row)
	}

	// here / kept legend only when visible.
	plain := ports.Port{Port: 5000, Protocol: "tcp", PID: 5, Process: "py", Cwd: "/x/api"}
	m = viewWith([]ports.Port{plain}, 130)
	if legend := m.legendLine(120); strings.Contains(legend, "here") || strings.Contains(legend, "kept") {
		t.Errorf("legend explains tags that are not visible: %q", legend)
	}
	here, kept := plain, plain
	here.Launched = true
	kept.Port, kept.Launched, kept.Kept = 5001, true, true
	m = viewWith([]ports.Port{here}, 130)
	if legend := m.legendLine(120); !strings.Contains(legend, "here") || strings.Contains(legend, "kept") {
		t.Errorf("legend with a launched port: %q", legend)
	}
	m = viewWith([]ports.Port{kept}, 130)
	if legend := m.legendLine(120); !strings.Contains(legend, "kept") || strings.Contains(legend, "here") {
		t.Errorf("legend with a kept port: %q", legend)
	}
	if row := dataRow(here, false, tagNone, 100); !strings.Contains(row, "here") {
		t.Errorf("row lacks the here tag: %q", row)
	}
	if row := dataRow(kept, false, tagNone, 100); !strings.Contains(row, "kept") {
		t.Errorf("row lacks the kept tag: %q", row)
	}

	// The container CLI tags are never translated.
	if row := dataRow(containerPort(), false, tagNone, 110); !strings.Contains(row, "podman") {
		t.Errorf("container CLI tag missing: %q", row)
	}
}

func TestEnglishSearchIsLanguageIndependent(t *testing.T) {
	list := sample()
	count := func() int {
		m := New()
		m.tab = tabAll
		m.all = list
		m.filter.SetValue("sshd")
		return len(m.visible())
	}
	es := count()
	useEnglish(t)
	if en := count(); en != es || en != 1 {
		t.Errorf("search results differ by language: es=%d en=%d", es, en)
	}
}

// assertFrame checks the layout invariants of a rendered screen.
func assertFrame(t *testing.T, name string, m Model, width int) {
	t.Helper()
	want := m.boxWidth()
	if m.screen != viewList {
		want = 0 // centered dialogs: only the width limit applies
	}
	for i, line := range strings.Split(m.View(), "\n") {
		if w := visibleWidth(line); w > width {
			t.Errorf("%s width %d: line %d is %d columns", name, width, i, w)
		}
		trimmed := strings.TrimLeft(line, " ")
		if want > 0 && (strings.HasPrefix(trimmed, "╭") || strings.HasPrefix(trimmed, "│") || strings.HasPrefix(trimmed, "╰")) {
			if got := visibleWidth(trimmed); got != want {
				t.Errorf("%s width %d: box line %d is %d columns, want %d", name, width, i, got, want)
			}
		}
	}
}

func TestLayoutInvariantsInBothLanguages(t *testing.T) {
	noPackage := t.TempDir() // an existing folder, so the npm warning applies
	for _, lang := range []i18n.Lang{i18n.EN, i18n.ES} {
		i18n.Set(lang)
		t.Cleanup(func() { i18n.Set(i18n.ES) })
		for _, width := range []int{46, 50, 56, 70, 90, 130} {
			m := englishList(width)
			assertFrame(t, string(lang)+" list", m, width)

			form := m
			form.openLaunch()
			form.form.keep = true
			assertFrame(t, string(lang)+" form", form, width)

			// The same form with the npm warning line inside the box.
			hint := setRow(form, rowDir, noPackage)
			if !strings.Contains(hint.View(), hintFragment()) {
				t.Fatalf("%s width %d: the npm warning is not on screen:\n%s", lang, width, hint.View())
			}
			assertFrame(t, string(lang)+" form npm warning", hint, width)

			kill := m
			kill.confirmPort = sample()[2]
			kill.screen = viewConfirm
			assertFrame(t, string(lang)+" kill", kill, width)

			stop := m
			stop.confirmPort = containerPort()
			stop.screen = viewConfirm
			assertFrame(t, string(lang)+" stop", stop, width)
		}
	}
}

func TestHeaderAlignedWithRowsInBothLanguages(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.EN, i18n.ES} {
		i18n.Set(lang)
		t.Cleanup(func() { i18n.Set(i18n.ES) })
		for _, inner := range []int{60, 80, 100, 120} {
			header := tableHeader(inner)
			row := dataRow(sample()[0], false, tagNone, inner)
			if visibleWidth(header) != inner || visibleWidth(row) != inner {
				t.Errorf("%s inner %d: header %d, row %d", lang, inner, visibleWidth(header), visibleWidth(row))
			}
			// PID is right-aligned in a fixed column: it must end where the
			// numeric pid of the row ends.
			processW, commandW, tagsW := columnWidths(inner)
			end := 2 + 10 + 1 + processW + 1 + 8
			if commandW > 0 {
				end += 1 + commandW
			}
			plain := ansiRe.ReplaceAllString(header, "")
			if got := strings.Index(plain, "PID") + 3; got != end {
				t.Errorf("%s inner %d: PID header ends at %d, column ends at %d (tags %d)", lang, inner, got, end, tagsW)
			}
			plainRow := ansiRe.ReplaceAllString(row, "")
			if got := strings.Index(plainRow, "10") + 2; got != end {
				t.Errorf("%s inner %d: pid cell ends at %d, want %d", lang, inner, got, end)
			}
		}
	}
}
