package ui

import (
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"openports/internal/i18n"
	"openports/internal/launch"
	"openports/internal/ports"
)

func key(s string) tea.KeyMsg {
	switch s {
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEscape}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "ctrl+u":
		return tea.KeyMsg{Type: tea.KeyCtrlU}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// press sends keys through the public Update and returns the model and the
// command produced by the last key.
func press(m Model, keys ...string) (Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, k := range keys {
		var next tea.Model
		next, cmd = m.Update(key(k))
		m = next.(Model)
	}
	return m, cmd
}

// feed sends a message through Update.
func feed(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

// quits runs cmd (with a short timeout, as some commands are timers) and
// reports whether it asks the program to quit.
func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		switch v := msg.(type) {
		case tea.QuitMsg:
			return true
		case tea.BatchMsg:
			for _, c := range v {
				if quits(c) {
					return true
				}
			}
		}
	case <-time.After(150 * time.Millisecond):
	}
	return false
}

// setRow focuses a row of a freshly opened form (0 = template) and replaces
// its text.
func setRow(m Model, row int, text string) Model {
	for i := 0; i < row; i++ {
		m, _ = press(m, "tab")
	}
	m, _ = press(m, "ctrl+u")
	if text != "" {
		m, _ = press(m, text)
	}
	for i := 0; i < row; i++ {
		m, _ = press(m, "shift+tab")
	}
	return m
}

func openForm(t *testing.T, width int) Model {
	t.Helper()
	m := New()
	t.Cleanup(m.Shutdown)
	m, _ = feed(m, tea.WindowSizeMsg{Width: width, Height: 36})
	m, _ = press(m, "n")
	if !strings.Contains(m.View(), "Levantar un puerto") {
		t.Fatalf("n no abrió el formulario:\n%s", m.View())
	}
	return m
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestNOpensFormAndEscClosesIt(t *testing.T) {
	m := openForm(t, 110)
	for _, want := range []string{"plantilla", "puerto", "carpeta", "comando", "mantener", "‹ Astro / Vite (npm) ›", "8080",
		"Tab: siguiente  ·  ←→: plantilla  ·  Espacio: mantener  ·  Enter: levantar  ·  Esc: cancelar"} {
		if !strings.Contains(m.View(), want) {
			t.Errorf("el formulario no muestra %q:\n%s", want, m.View())
		}
	}
	m, cmd := press(m, "esc")
	if cmd != nil {
		t.Errorf("esc no debería producir comandos")
	}
	v := m.View()
	if strings.Contains(v, "Levantar un puerto") || !strings.Contains(v, "Puertos") {
		t.Errorf("esc debía volver a la lista:\n%s", v)
	}
}

func TestListFooterMentionsLaunchKey(t *testing.T) {
	m := New()
	if !strings.Contains(m.View(), "n: levantar") {
		t.Errorf("el pie de la lista no menciona n: levantar")
	}
}

func TestNDoesNotOpenFormWhileFilterIsFocused(t *testing.T) {
	m := New()
	m, _ = press(m, "/", "n")
	if strings.Contains(m.View(), "Levantar un puerto") {
		t.Fatalf("n abrió el formulario con el filtro enfocado")
	}
	if m.filter.Value() != "n" {
		t.Errorf("el filtro debía recibir la n, tiene %q", m.filter.Value())
	}
}

func TestTemplateComboFillsCommand(t *testing.T) {
	m := openForm(t, 110)
	m, _ = press(m, "right")
	v := m.View()
	if !strings.Contains(v, "‹ Next.js (npm) ›") || !strings.Contains(v, "npm run dev -- -p 8080") {
		t.Errorf("→ debía elegir Next.js y llenar el comando:\n%s", v)
	}
	// From the second template, walk to the last one (Personalizado).
	for i := 2; i < len(launch.Templates); i++ {
		m, _ = press(m, "right")
	}
	if v := m.View(); !strings.Contains(v, "‹ Personalizado ›") || strings.Contains(v, "se ejecutará:") {
		t.Errorf("Personalizado debía vaciar el comando:\n%s", v)
	}
	// Wraps around in both directions; Personalizado is last.
	m, _ = press(m, "right")
	if !strings.Contains(m.View(), "‹ Astro / Vite (npm) ›") {
		t.Errorf("→ desde el último debía volver al primero")
	}
	m, _ = press(m, "left")
	if !strings.Contains(m.View(), "‹ Personalizado ›") {
		t.Errorf("← desde el primero debía ir a Personalizado")
	}
	// The user can then edit the command freely.
	m, _ = press(m, "tab", "tab", "tab", "make run {port}")
	if !strings.Contains(m.View(), "se ejecutará: PORT=8080 make run 8080") {
		t.Errorf("el comando libre no se reflejó:\n%s", m.View())
	}
}

func TestArrowsMoveCursorOutsideTemplateRow(t *testing.T) {
	m := openForm(t, 110)
	m, _ = press(m, "tab", "tab", "tab") // comando
	m, _ = press(m, "left", "left")
	if !strings.Contains(m.View(), "‹ Astro / Vite (npm) ›") {
		t.Errorf("← en el comando no debía cambiar la plantilla")
	}
	m, _ = press(m, "up", "up") // carpeta -> puerto
	m, _ = press(m, "right")
	if !strings.Contains(m.View(), "‹ Astro / Vite (npm) ›") {
		t.Errorf("→ en el puerto no debía cambiar la plantilla")
	}
	m, _ = press(m, "up", "right") // plantilla
	if !strings.Contains(m.View(), "‹ Next.js (npm) ›") {
		t.Errorf("→ en la plantilla debía cambiarla:\n%s", m.View())
	}
}

func TestFocusedRowIsMarked(t *testing.T) {
	m := openForm(t, 110)
	find := func(m Model, label string) string {
		for _, l := range strings.Split(m.View(), "\n") {
			if strings.Contains(l, label) {
				return l
			}
		}
		return ""
	}
	if !strings.Contains(find(m, "plantilla"), "❯") || strings.Contains(find(m, "puerto  "), "❯") {
		t.Errorf("el marcador debía estar en plantilla")
	}
	m, _ = press(m, "down")
	if !strings.Contains(find(m, "puerto  "), "❯") || strings.Contains(find(m, "plantilla"), "❯") {
		t.Errorf("el marcador debía pasar a puerto")
	}
}

func TestQDoesNotQuitInsideForm(t *testing.T) {
	m := openForm(t, 110)
	m, cmd := press(m, "q")
	if quits(cmd) {
		t.Fatalf("q cerró la app desde la fila de plantilla")
	}
	m, cmd = press(m, "tab", "tab", "tab", "q")
	if quits(cmd) {
		t.Fatalf("q cerró la app desde el comando")
	}
	if !strings.Contains(m.View(), "Levantar un puerto") || !strings.Contains(m.View(), "{port}q") {
		t.Errorf("la q debía escribirse en el comando:\n%s", m.View())
	}
}

func TestCtrlCQuitsFromForm(t *testing.T) {
	m := openForm(t, 110)
	_, cmd := press(m, "ctrl+c")
	if !quits(cmd) {
		t.Errorf("ctrl+c debía cerrar la app")
	}
}

func TestPortFieldAcceptsOnlyDigits(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, "")
	m, _ = press(m, "tab")
	m, _ = press(m, "a", "b", "9", " ", "0", "-")
	if !strings.Contains(m.View(), "PORT=90 npm") {
		t.Errorf("el puerto debía quedar en 90:\n%s", m.View())
	}
}

func TestPreviewShowsExpandedCommand(t *testing.T) {
	dir := "/tmp"
	m := openForm(t, 110)
	m = setRow(m, 1, "5555")
	m = setRow(m, 2, dir)
	want := "se ejecutará: PORT=5555 npm run dev -- --port 5555  en " + dir
	if !strings.Contains(m.View(), want) {
		t.Errorf("falta la vista previa %q:\n%s", want, m.View())
	}
}

func TestPreviewShowsHintWhenIncomplete(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, "")
	v := m.View()
	if strings.Contains(v, "se ejecutará:") || !strings.Contains(v, "completa el puerto y el comando") {
		t.Errorf("sin puerto debía mostrar la pista:\n%s", v)
	}
}

func TestDefaultFolderIsCwdWithTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(home)
	m := openForm(t, 110)
	if !strings.Contains(m.View(), "en ~") || strings.Contains(m.View(), home) {
		t.Errorf("la carpeta por defecto debía mostrarse con ~:\n%s", m.View())
	}
}

// run executes the command returned by enter and feeds the result back.
func run(t *testing.T, m Model, cmd tea.Cmd) (Model, tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatalf("enter debía devolver un comando")
	}
	return feed(m, cmd())
}

func TestInvalidPortShowsErrorAndLaunchesNothing(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, "0")
	// The folder must look like an npm project: the npm pre-check speaks
	// before the launcher, so without this the test would show that reason
	// instead of the port one it is about.
	invalidPortFolder := t.TempDir()
	writePackageJSON(t, invalidPortFolder)
	m = setRow(m, 2, invalidPortFolder)
	m, cmd := press(m, "enter")
	m, next := run(t, m, cmd)
	v := m.View()
	if !strings.Contains(v, "Levantar un puerto") || !strings.Contains(v, "el puerto 0 no es válido") {
		t.Errorf("faltó el error del puerto inválido:\n%s", v)
	}
	if next != nil {
		t.Errorf("un error no debía recargar la lista")
	}
}

func TestEmptyPortShowsError(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, "")
	m, _ = press(m, "enter")
	if !strings.Contains(m.View(), i18n.T("ui.form.err.port_missing")) {
		t.Errorf("faltó el error de puerto vacío:\n%s", m.View())
	}
}

func TestMissingFolderShowsError(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, itoa(freePort(t)))
	m = setRow(m, 2, "/no/existe/para/nada")
	m, cmd := press(m, "enter")
	m, _ = run(t, m, cmd)
	if v := m.View(); !strings.Contains(v, "no existe o no se puede leer") || !strings.Contains(v, "Levantar un puerto") {
		t.Errorf("faltó el error de carpeta:\n%s", v)
	}
}

func TestEmptyCommandShowsError(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, itoa(freePort(t)))
	m = setRow(m, 2, t.TempDir())
	m = setRow(m, 3, "")
	m, cmd := press(m, "enter")
	m, _ = run(t, m, cmd)
	if !strings.Contains(m.View(), "falta el comando a ejecutar") {
		t.Errorf("faltó el error de comando:\n%s", m.View())
	}
}

func TestLongErrorStaysInsideBox(t *testing.T) {
	long := "el comando terminó: " + strings.Repeat("palabra ", 60) + strings.Repeat("x", 200)
	for _, w := range []int{46, 70, 130} {
		m := openForm(t, w)
		m, _ = feed(m, launchResultMsg{port: 8080, err: errString(long)})
		assertFormFits(t, m, w)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestSuccessReturnsToListAndReloads(t *testing.T) {
	m := openForm(t, 110)
	m.errMsg = "algo viejo"
	m, cmd := feed(m, launchResultMsg{port: 8080})
	if cmd == nil {
		t.Errorf("el éxito debía recargar los puertos")
	}
	v := m.View()
	if strings.Contains(v, "Levantar un puerto") || strings.Contains(v, "algo viejo") {
		t.Errorf("tras el éxito debía verse la lista limpia:\n%s", v)
	}
}

func TestEnterIgnoredWhileLaunching(t *testing.T) {
	m := openForm(t, 110)
	m = setRow(m, 1, itoa(freePort(t)))
	m = setRow(m, 2, t.TempDir())
	m = setRow(m, 3, "sleep 30")
	m, cmd := press(m, "enter")
	if cmd == nil || !strings.Contains(m.View(), "levantando…") {
		t.Fatalf("enter debía iniciar y mostrar levantando…")
	}
	m, cmd = press(m, "enter")
	if cmd != nil {
		t.Errorf("enter durante el arranque debía ignorarse")
	}
}

func TestFormFitsTerminalWidth(t *testing.T) {
	for _, w := range []int{46, 50, 56, 70, 90, 130} {
		m := openForm(t, w)
		assertFormFits(t, m, w)
		m, _ = press(m, "right", "right", "right", "tab", "tab", "tab", strings.Repeat("comando-largo ", 20))
		assertFormFits(t, m, w)
		m, _ = feed(m, launchResultMsg{err: errString("falló: " + strings.Repeat("y", 300))})
		assertFormFits(t, m, w)
	}
}

func assertFormFits(t *testing.T, m Model, w int) {
	t.Helper()
	boxW := -1
	for _, line := range strings.Split(m.View(), "\n") {
		if got := visibleWidth(line); got > w {
			t.Errorf("ancho %d: línea de %d columnas: %q", w, got, line)
		}
		trim := strings.TrimLeft(line, " ")
		if strings.HasPrefix(trim, "╭") || strings.HasPrefix(trim, "│") || strings.HasPrefix(trim, "╰") {
			bw := visibleWidth(trim)
			if boxW == -1 {
				boxW = bw
			}
			if bw != boxW {
				t.Errorf("ancho %d: línea de caja de %d columnas, esperaba %d: %q", w, bw, boxW, line)
			}
		}
	}
	if boxW == -1 {
		t.Errorf("ancho %d: no se dibujó la caja", w)
	}
}

func TestLaunchedPortGetsTagAndLegend(t *testing.T) {
	p := ports.Port{Port: 8080, Protocol: "tcp", PID: 1, Process: "python3", Launched: true}
	if row := dataRow(p, false, tagNone, 90); !strings.Contains(row, "aquí") {
		t.Errorf("la fila no muestra aquí: %q", row)
	}
	p.Launched = false
	if row := dataRow(p, false, tagNone, 90); strings.Contains(row, "aquí") {
		t.Errorf("la fila muestra aquí sin haber sido levantado: %q", row)
	}

	m := New()
	m.tab = tabAll
	m.all = []ports.Port{{Port: 8080, Protocol: "tcp", PID: 1, Process: "python3", Launched: true}}
	if v := m.View(); !strings.Contains(v, "aquí") || !strings.Contains(v, "levantado desde ports, se cierra al salir") {
		t.Errorf("faltó la etiqueta o la leyenda:\n%s", v)
	}
	m.all[0].Launched = false
	if strings.Contains(m.View(), "levantado desde ports") {
		t.Errorf("la leyenda no debía aparecer sin puertos levantados aquí")
	}
}

func TestShutdownIsSafeOnFreshModel(t *testing.T) {
	New().Shutdown()
	New().Shutdown()
}

func TestQOnListShutsDown(t *testing.T) {
	// The launcher is empty, so this only checks quitting still works.
	_, cmd := press(New(), "q")
	if !quits(cmd) {
		t.Errorf("q en la lista debía cerrar")
	}
}

// An error from a previous Enter must not linger while the user fixes the
// field: typing (or moving between rows) clears it.
func TestFormErrorClearsWhenEditing(t *testing.T) {
	m := openForm(t, 110)
	m, _ = press(m, "tab") // port row
	m, _ = press(m, "ctrl+u", "enter")
	missing := i18n.T("ui.form.err.port_missing")
	if !strings.Contains(m.View(), missing) {
		t.Fatalf("con el puerto vacío, Enter debía avisar que falta el puerto:\n%s", m.View())
	}
	m, _ = press(m, "4")
	if strings.Contains(m.View(), missing) {
		t.Errorf("el error debía desaparecer al escribir el puerto:\n%s", m.View())
	}
}
