package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/i18n"
	"openports/internal/ports"
)

// listModel is a list screen with data in it, sized, ready to take keys.
func listModel(t *testing.T, width int) Model {
	t.Helper()
	m := New()
	t.Cleanup(m.Shutdown)
	m.tab = tabAll
	m.all = sample()
	m.lastRefresh = time.Now()
	m, _ = feed(m, tea.WindowSizeMsg{Width: width, Height: 36})
	return m
}

// restoredLang pins the language back for the rest of the package run, which
// TestMain started in Spanish.
func restoredLang(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { i18n.Set(i18n.ES) })
}

func TestSTogglesLanguageOnTheList(t *testing.T) {
	restoredLang(t)
	i18n.Set(i18n.EN)
	m := listModel(t, 130)

	m, cmd := press(m, "s")
	if cmd != nil {
		t.Errorf("toggling the language must not schedule any work")
	}
	if i18n.Current() != i18n.ES {
		t.Fatalf("s did not switch to Spanish, current = %q", i18n.Current())
	}
	v := m.View()
	for _, want := range []string{"desarrollo", "críticos", "s: idioma", "idioma: español"} {
		if !strings.Contains(v, want) {
			t.Errorf("Spanish screen lacks %q:\n%s", want, v)
		}
	}

	// A second press returns to the language the screen started in.
	m, _ = press(m, "s")
	if i18n.Current() != i18n.EN {
		t.Fatalf("the second s did not come back to English, current = %q", i18n.Current())
	}
	v = m.View()
	for _, want := range []string{"critical", "s: lang", "q: quit", "language: English"} {
		if !strings.Contains(v, want) {
			t.Errorf("English screen lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "toggled list", v)
}

// Every part of the chrome is drawn from the catalog while rendering, so a
// model built in one language shows the other one right after the toggle.
func TestToggleRendersEveryScreenPartInNewLanguage(t *testing.T) {
	restoredLang(t)
	i18n.Set(i18n.ES)
	m := listModel(t, 150)
	m.all = append(m.all,
		ports.Port{Port: 5000, Protocol: "tcp", PID: 5, Process: "py", Launched: true, Kept: true},
		containerPort(),
	)

	m, _ = press(m, "s")
	if i18n.Current() != i18n.EN {
		t.Fatalf("s did not switch to English, current = %q", i18n.Current())
	}
	v := m.View()
	for _, want := range []string{
		"Ports", "last refresh", "filter", "PORT", "PROCESS", "COMMAND", "PID",
		"no project", "\u25b8 containers", "image: nginx:latest", "all", "dev", "critical",
		"infra", "kept", "started from ports", "s: lang",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("English screen lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "toggled list", v)

	// The placeholder was written into the text input when the model was
	// built: it must follow the language of the screen, not of its birth.
	m, _ = press(m, "/")
	if v := m.View(); !strings.Contains(v, i18n.T("ui.filter.placeholder")) {
		t.Errorf("the filter placeholder is stuck in the old language:\n%s", v)
	}
}

func TestToggleNoticeShowsAndClearsOnNextKey(t *testing.T) {
	restoredLang(t)
	i18n.Set(i18n.EN)
	m := listModel(t, 130)

	m, _ = press(m, "s")
	want := i18n.T("ui.notice.lang")
	if m.notice != want {
		t.Errorf("notice = %q, want %q", m.notice, want)
	}
	if v := m.View(); !strings.Contains(v, want) {
		t.Errorf("the notice is not on screen:\n%s", v)
	}
	m, _ = press(m, "j")
	if m.notice != "" {
		t.Errorf("the notice must clear on the next key, got %q", m.notice)
	}
}

func TestSDoesNotToggleWhileFilterIsFocused(t *testing.T) {
	restoredLang(t)
	i18n.Set(i18n.EN)
	m := listModel(t, 130)

	m, _ = press(m, "/", "s")
	if i18n.Current() != i18n.EN {
		t.Errorf("s inside the filter changed the language to %q", i18n.Current())
	}
	if m.filter.Value() != "s" {
		t.Errorf("s must be typed into the filter, value = %q", m.filter.Value())
	}
}

func TestSDoesNotToggleInsideForm(t *testing.T) {
	restoredLang(t)
	i18n.Set(i18n.EN)
	m := listModel(t, 130)
	m, _ = press(m, "n")
	m, _ = press(m, "tab", "tab", "tab") // the command row
	before := i18n.Current()

	m, _ = press(m, "s")
	if i18n.Current() != before {
		t.Errorf("s inside the form changed the language to %q", i18n.Current())
	}
	if got := m.form.command.Value(); !strings.HasSuffix(got, "s") {
		t.Errorf("s must be typed into the command, value = %q", got)
	}
}

func TestSDoesNotToggleInConfirm(t *testing.T) {
	restoredLang(t)
	i18n.Set(i18n.EN)
	m := listModel(t, 130)
	m.confirmPort = m.all[2]
	m, _ = press(m, "enter")
	if m.screen != viewConfirm {
		t.Fatalf("Enter did not open the confirmation:\n%s", m.View())
	}

	m, _ = press(m, "s")
	if i18n.Current() != i18n.EN {
		t.Errorf("s in a confirmation changed the language to %q", i18n.Current())
	}
	if m.screen != viewConfirm {
		t.Errorf("s must leave the confirmation open")
	}
}

// The toggle is a display choice for this run only: it writes no environment
// variable and no file.
func TestToggleWritesNothing(t *testing.T) {
	restoredLang(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PORTS_LANG", "en")
	i18n.Set(i18n.EN)

	m := listModel(t, 130)
	m, _ = press(m, "s")
	m, _ = press(m, "s")
	m.View()

	if got := os.Getenv("PORTS_LANG"); got != "en" {
		t.Errorf("PORTS_LANG = %q, the toggle must leave it alone", got)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("the toggle wrote into HOME: %v", entries)
	}
}

func TestFooterMentionsLanguageKeyInBothLanguages(t *testing.T) {
	restoredLang(t)
	for _, c := range []struct {
		lang i18n.Lang
		tail string // the last entry, which must survive on a wide screen
		want string
	}{
		{i18n.EN, "q: quit", "s: lang"},
		{i18n.ES, "q: salir", "s: idioma"},
	} {
		i18n.Set(c.lang)
		wide := listModel(t, 200)
		got := wide.footerLine(wide.boxWidth())
		if !strings.Contains(got, c.want) {
			t.Errorf("%s footer lacks %q: %q", c.lang, c.want, got)
		}
		if !strings.Contains(got, c.tail) {
			t.Errorf("%s footer cut its own tail %q: %q", c.lang, c.tail, got)
		}
		if w := visibleWidth(got); w > wide.boxWidth() {
			t.Errorf("%s footer is %d columns, box is %d", c.lang, w, wide.boxWidth())
		}

		// Narrow terminals: the footer is cut, never wider than the box.
		for _, width := range []int{46, 50, 56} {
			narrow := listModel(t, width)
			if w := visibleWidth(narrow.footerLine(narrow.boxWidth())); w > narrow.boxWidth() {
				t.Errorf("%s width %d: footer is %d columns, box is %d", c.lang, width, w, narrow.boxWidth())
			}
		}
	}
}
