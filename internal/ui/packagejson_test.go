package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/i18n"
)

// TestNeedsPackageJSON pins the rule the user asked for: npm, and only npm.
// Nothing else is guessed about, so a command that does not start with "npm"
// is nobody's business here.
func TestNeedsPackageJSON(t *testing.T) {
	for _, c := range []struct {
		command string
		want    bool
	}{
		{"npm run dev", true},
		{"npm start", true},
		{"  npm start", true},
		{"npm\t--prefix web run dev", true},
		{"npm run dev -- --port {port}", true},
		{"pnpm dev", false},
		{"yarn dev", false},
		{"node server.js", false},
		{"python3 -m http.server {port}", false},
		{"docker run nginx", false},
		{"make run {port}", false},
		{"npmx run", false},
		{"npm", false},
		{"", false},
		{"   ", false},
		{"NPM run dev", false},
	} {
		if got := needsPackageJSON(c.command); got != c.want {
			t.Errorf("needsPackageJSON(%q) = %v, want %v", c.command, got, c.want)
		}
	}
}

// npmFormAt opens the launch form on a width-column terminal and points its
// folder row at dir. The first template is an npm one, which is exactly the
// case the warning is about.
func npmFormAt(t *testing.T, width int, dir string) Model {
	t.Helper()
	m := New()
	t.Cleanup(m.Shutdown)
	m, _ = feed(m, tea.WindowSizeMsg{Width: width, Height: 36})
	m, _ = press(m, "n")
	if !strings.Contains(m.View(), i18n.T("ui.form.title")) {
		t.Fatalf("n did not open the form:\n%s", m.View())
	}
	return setRow(m, rowDir, dir)
}

func TestFormWarnsWhenNpmFolderHasNoPackageJSON(t *testing.T) {
	m := npmFormAt(t, 110, t.TempDir())
	want := i18n.T("ui.form.hint.no_package")
	if v := m.View(); !strings.Contains(v, want) {
		t.Errorf("the npm warning %q is missing:\n%s", want, v)
	}
}

// The warning follows the rule, not the keystrokes: as soon as the folder or
// the command stops matching it, the line is gone.
func TestFormWarningStopsWhenRuleStopsApplying(t *testing.T) {
	warn := i18n.T("ui.form.hint.no_package")

	// Without this baseline the negative checks below would prove nothing.
	if v := npmFormAt(t, 110, t.TempDir()).View(); !strings.Contains(v, warn) {
		t.Fatalf("the npm warning %q is not on screen to begin with:\n%s", warn, v)
	}

	m := setRow(npmFormAt(t, 110, t.TempDir()), rowCommand, "pnpm dev")
	if v := m.View(); strings.Contains(v, warn) {
		t.Errorf("a non-npm command must not warn:\n%s", v)
	}

	m = npmFormAt(t, 110, "/no/existe/para/nada")
	if v := m.View(); strings.Contains(v, warn) {
		t.Errorf("a folder that is not there is the launcher's news, not a missing package.json:\n%s", v)
	}

	withPackage := t.TempDir()
	writePackageJSON(t, withPackage)
	if v := npmFormAt(t, 110, withPackage).View(); strings.Contains(v, warn) {
		t.Errorf("a folder that has package.json must not warn:\n%s", v)
	}
}

func TestEnterRefusesNpmInFolderWithoutPackageJSON(t *testing.T) {
	m, cmd := press(npmFormAt(t, 110, t.TempDir()), "enter")
	if cmd != nil {
		t.Errorf("npm with no package.json must launch nothing, got a command:\n%s", m.View())
	}
	if m.form.busy {
		t.Errorf("a refused launch must not mark the form busy")
	}
	want := i18n.T("ui.form.err.no_package")
	if m.form.err != want {
		t.Errorf("form error = %q, want %q", m.form.err, want)
	}
	// The reason is long, so it reaches the screen wrapped: check that the
	// screen shows it rather than a raw launcher failure.
	v := m.View()
	if !strings.Contains(v, "! ") || !strings.Contains(v, "package.json") || strings.Contains(v, i18n.T("ui.form.starting")) {
		t.Errorf("the refusal is not on screen, or it claims to be starting:\n%s", v)
	}
}

// The same Enter must get past the check once the folder looks like a project:
// what is asserted here is only that this rule no longer stops it.
func TestEnterPassesOncePackageJSONExists(t *testing.T) {
	dir := t.TempDir()
	m := npmFormAt(t, 110, dir)
	m = setRow(m, rowPort, itoa(freePort(t)))
	if _, cmd := press(m, "enter"); cmd != nil {
		t.Fatalf("the setup must be refused before the package.json exists")
	}

	writePackageJSON(t, dir)
	m, cmd := press(m, "enter")
	if cmd == nil {
		t.Errorf("with a package.json the launch must be handed to the launcher:\n%s", m.View())
	}
	if m.form.err == i18n.T("ui.form.err.no_package") {
		t.Errorf("the refusal must not survive a folder that has package.json:\n%s", m.View())
	}
}

// A folder that is missing entirely keeps the behaviour it had: the launcher
// reports it, this rule stays out of the way.
func TestEnterLeavesMissingFolderToLauncher(t *testing.T) {
	m, cmd := press(setRow(npmFormAt(t, 110, "/no/existe/para/nada"), rowPort, itoa(freePort(t))), "enter")
	if cmd == nil {
		t.Fatalf("a missing folder must still reach the launcher")
	}
	if m.form.err == i18n.T("ui.form.err.no_package") {
		t.Errorf("the npm rule spoke about a folder that is not there:\n%s", m.View())
	}
}

// The order the user asked for: the port is what is checked first.
func TestPortMissingWinsOverPackageJSON(t *testing.T) {
	m, cmd := press(setRow(npmFormAt(t, 110, t.TempDir()), rowPort, ""), "enter")
	if cmd != nil {
		t.Errorf("an empty port must launch nothing")
	}
	if want := i18n.T("ui.form.err.port_missing"); m.form.err != want {
		t.Errorf("form error = %q, want the port reason %q:\n%s", m.form.err, want, m.View())
	}
	if strings.Contains(m.View(), i18n.T("ui.form.err.no_package")) {
		t.Errorf("the port reason must not be doubled by the npm one:\n%s", m.View())
	}
}

// hintFragment is a piece of the warning that survives truncation, so the
// layout test can prove the warning is on screen at any width.
func hintFragment() string {
	if i18n.Current() == i18n.EN {
		return "heads up"
	}
	return "ojo"
}

// The box gains the warning line without ever breaking: no line leaves the
// terminal, every box line keeps the box width, in both languages.
func TestFormWithPackageJSONWarningFitsWidths(t *testing.T) {
	empty := t.TempDir()
	for _, lang := range []i18n.Lang{i18n.EN, i18n.ES} {
		i18n.Set(lang)
		t.Cleanup(func() { i18n.Set(i18n.ES) })
		for _, w := range []int{46, 50, 56, 70, 90, 130} {
			m := npmFormAt(t, w, empty)
			if !strings.Contains(m.View(), hintFragment()) {
				t.Fatalf("%s width %d: the warning is not on screen, so this test would prove nothing:\n%s", lang, w, m.View())
			}
			assertFormFits(t, m, w)

			// The refusal puts the long reason next to the warning: the box
			// must still hold its shape.
			m, _ = press(m, "enter")
			assertFormFits(t, m, w)
		}
	}
}

func writePackageJSON(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Pins the check order: with an out-of-range port AND an npm command in a
// folder without package.json, the npm reason is shown first (the port range
// is still validated by the launcher once the folder is fixed).
func TestNpmReasonWinsOverOutOfRangePort(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, "0")
	m = setRow(m, 2, t.TempDir())
	m, cmd := press(m, "enter")
	if cmd != nil {
		t.Fatal("no debía lanzarse nada")
	}
	// The rendered error wraps inside the box, so pin the exact error state
	// (same approach as the port-missing test in i18n_test.go).
	if want := i18n.T("ui.form.err.no_package"); m.form.err != want {
		t.Errorf("form error = %q, want the npm reason %q", m.form.err, want)
	}
}
