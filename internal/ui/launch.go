package ui

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"openports/internal/i18n"
	"openports/internal/launch"
	"openports/internal/ports"
)

// Rows of the launch form, in focus order.
const (
	rowTemplate = iota
	rowPort
	rowDir
	rowCommand
	rowKeep
	rowCount
)

const (
	defaultLaunchPort = "8080"
	formMaxBoxWidth   = 70
	maxErrorLines     = 8
)

// formLabelKeys are the catalog keys of the form row names, by row.
var formLabelKeys = [rowCount]string{
	"ui.form.label.template", "ui.form.label.port", "ui.form.label.dir",
	"ui.form.label.command", "ui.form.label.keep",
}

// formLabels are the row names in the current language and the width of the
// label column: the widest name plus one gap column.
func formLabels() (labels [rowCount]string, width int) {
	for i, key := range formLabelKeys {
		labels[i] = i18n.T(key)
		if w := visibleWidth(labels[i]); w+1 > width {
			width = w + 1
		}
	}
	return labels, width
}

// launchForm is the state of the "start a port" screen.
type launchForm struct {
	template int
	port     textinput.Model
	dir      textinput.Model
	command  textinput.Model
	keep     bool // checkbox: the process outlives the TUI
	focus    int
	busy     bool
	err      string
}

// launchResultMsg is the outcome of Launcher.Start.
type launchResultMsg struct {
	port int
	keep bool
	err  error
}

func newInput(value string) textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.TextStyle = lipgloss.NewStyle().Foreground(colText)
	in.PlaceholderStyle = lipgloss.NewStyle().Foreground(colOverlay)
	in.Cursor.SetMode(cursor.CursorStatic) // no blink ticks to route
	in.SetValue(value)
	return in
}

// newLaunchForm builds the form with its defaults: the first template, port
// 8080 and the current folder.
func newLaunchForm() launchForm {
	dir, err := os.Getwd()
	if err != nil || dir == "" {
		dir = homeDir()
	}
	f := launchForm{
		port:    newInput(defaultLaunchPort),
		dir:     newInput(tildeHome(dir)),
		command: newInput(launch.Templates[0].Command),
	}
	f.port.CharLimit = 5
	f.port.Placeholder = "8080"
	f.command.Placeholder = i18n.T("ui.form.command_placeholder")
	return f
}

// Shutdown stops every process launched from this program, children included.
func (m Model) Shutdown() {
	if m.launcher != nil {
		m.launcher.StopAll()
	}
}

// KeptSummary describes, one line per port, the processes that stay alive
// after the TUI quits, for printing to the normal terminal.
func (m Model) KeptSummary() []string {
	if m.launcher == nil {
		return nil
	}
	var lines []string
	for _, port := range m.launcher.Kept() {
		lines = append(lines, i18n.T("ui.kept.summary", port, tildeHome(launch.LogFile(port))))
	}
	return lines
}

// openLaunch shows the form with a clean error line.
func (m *Model) openLaunch() {
	m.screen = viewLaunch
	m.form.err = ""
	m.form.setFocus(m.form.focus)
}

// setFocus moves the cursor to a row, wrapping around.
func (f *launchForm) setFocus(row int) {
	f.focus = (row%rowCount + rowCount) % rowCount
	f.port.Blur()
	f.dir.Blur()
	f.command.Blur()
	switch f.focus {
	case rowPort:
		f.port.Focus()
	case rowDir:
		f.dir.Focus()
	case rowCommand:
		f.command.Focus()
	}
}

// cycleTemplate selects the next or previous template and fills the command.
func (f *launchForm) cycleTemplate(delta int) {
	n := len(launch.Templates)
	f.template = ((f.template+delta)%n + n) % n
	f.command.SetValue(launch.Templates[f.template].Command)
	f.command.SetCursor(len(f.command.Value()))
}

func (m Model) handleLaunchKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	f := &m.form
	switch key.String() {
	case "ctrl+c":
		m.Shutdown()
		return m, tea.Quit
	case "esc":
		m.screen = viewList
		f.port.Blur()
		f.dir.Blur()
		f.command.Blur()
		return m, nil
	case "enter":
		return m.startLaunch()
	case "tab", "down":
		f.setFocus(f.focus + 1)
		return m, nil
	case "shift+tab", "up":
		f.setFocus(f.focus - 1)
		return m, nil
	}

	// Any edit or movement means the user is fixing the form: drop the
	// stale error from a previous Enter so it never lingers over new input.
	f.err = ""

	switch f.focus {
	case rowKeep:
		switch key.String() {
		case " ", "x":
			f.keep = !f.keep
		}
		return m, nil
	case rowTemplate:
		switch key.String() {
		case "right":
			f.cycleTemplate(1)
		case "left":
			f.cycleTemplate(-1)
		}
		return m, nil
	case rowPort:
		key, ok := digitsOnly(key)
		if !ok {
			return m, nil
		}
		var cmd tea.Cmd
		f.port, cmd = f.port.Update(key)
		return m, cmd
	case rowDir:
		var cmd tea.Cmd
		f.dir, cmd = f.dir.Update(key)
		return m, cmd
	default:
		var cmd tea.Cmd
		f.command, cmd = f.command.Update(key)
		return m, cmd
	}
}

// digitsOnly drops everything but digits from typed or pasted text; control
// keys (cursor, backspace…) pass through. ok is false when nothing is left.
func digitsOnly(key tea.KeyMsg) (tea.KeyMsg, bool) {
	switch key.Type {
	case tea.KeyRunes:
		var keep []rune
		for _, r := range key.Runes {
			if r >= '0' && r <= '9' {
				keep = append(keep, r)
			}
		}
		key.Runes = keep
		return key, len(keep) > 0
	case tea.KeySpace:
		return key, false
	}
	return key, true
}

// needsPackageJSON reports whether a command is one that only works inside an
// npm project. Only npm is claimed here: no other tool is guessed about, so
// pnpm, yarn, node or a container command never match.
func needsPackageJSON(command string) bool {
	c := strings.TrimSpace(command)
	return strings.HasPrefix(c, "npm ") || strings.HasPrefix(c, "npm\t")
}

// folderLacksPackage reports whether dir is a folder that is really there and
// has no package.json in it. A path that is missing or is not a folder is not
// reported: the launcher explains that case better than this hint can. A
// package.json that cannot be read is not called missing either, because this
// only claims to know about npm.
func folderLacksPackage(dir string) bool {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, "package.json"))
	return errors.Is(err, os.ErrNotExist)
}

// npmNeedsProject is the single rule behind the live form hint and the
// Enter-time error: an npm command pointed at an existing folder that has no
// package.json for it to read. Both sides call it, so they cannot drift apart.
func (f launchForm) npmNeedsProject() bool {
	return needsPackageJSON(f.command.Value()) && folderLacksPackage(expandHome(f.dir.Value()))
}

// expandHome turns a leading ~ into the home directory.
func expandHome(path string) string {
	path = strings.TrimSpace(path)
	home := homeDir()
	if home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") {
		return home + path[1:]
	}
	return path
}

// spec reads the form into a launch.Spec. ok is false when the port is not a
// number at all.
func (f launchForm) spec() (launch.Spec, bool) {
	port, err := strconv.Atoi(strings.TrimSpace(f.port.Value()))
	return launch.Spec{
		Port:    port,
		Dir:     expandHome(f.dir.Value()),
		Command: strings.TrimSpace(f.command.Value()),
		Keep:    f.keep,
	}, err == nil
}

// portNumber is the typed port, or the default when it is not a number yet.
func (f launchForm) portNumber() int {
	port, err := strconv.Atoi(strings.TrimSpace(f.port.Value()))
	if err != nil {
		port, _ = strconv.Atoi(defaultLaunchPort)
	}
	return port
}

// startLaunch runs the launcher in a command: Start can block for seconds.
func (m Model) startLaunch() (tea.Model, tea.Cmd) {
	if m.form.busy {
		return m, nil
	}
	spec, ok := m.form.spec()
	if !ok {
		m.form.err = i18n.T("ui.form.err.port_missing")
		return m, nil
	}
	// Before the launcher runs: npm in a folder with no package.json would
	// only say "ENOENT", which names neither the folder nor the fix.
	if m.form.npmNeedsProject() {
		m.form.err = i18n.T("ui.form.err.no_package")
		return m, nil
	}
	m.form.err = ""
	m.form.busy = true
	launcher := m.launcher
	return m, func() tea.Msg {
		return launchResultMsg{port: spec.Port, keep: spec.Keep, err: launcher.Start(spec)}
	}
}

// onLaunchResult leaves the form on success and keeps it, with the real
// reason, on failure.
func (m Model) onLaunchResult(msg launchResultMsg) (tea.Model, tea.Cmd) {
	m.form.busy = false
	if msg.err != nil {
		m.form.err = msg.err.Error()
		return m, nil
	}
	m.errMsg = ""
	m.notice = i18n.T("ui.notice.started", msg.port)
	if msg.keep {
		m.notice += i18n.T("ui.notice.kept", tildeHome(launch.LogFile(msg.port)))
	}
	m.form = newLaunchForm()
	m.screen = viewList
	return m, loadPorts
}

// markLaunched flags the ports this program started.
func (m Model) markLaunched(list []ports.Port) {
	var kept []int
	if m.launcher != nil {
		kept = m.launcher.Kept()
	}
	for i := range list {
		list[i].Launched = m.launcher != nil && m.launcher.Running(list[i].Port)
		list[i].Kept = list[i].Launched && slices.Contains(kept, list[i].Port)
	}
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// wrapText breaks s into lines of at most width columns. Words longer than a
// line are cut; terminal escapes in command output are dropped.
func wrapText(s string, width int) []string {
	s = ansiRe.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r >= 0x20 && r != 0x7f {
			return r
		}
		return -1
	}, strings.ReplaceAll(s, "\r\n", "\n"))

	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			for visibleWidth(word) > width {
				if line != "" {
					out = append(out, line)
					line = ""
				}
				head, rest := cutWidth(word, width)
				out = append(out, head)
				word = rest
			}
			switch {
			case line == "":
				line = word
			case visibleWidth(line)+1+visibleWidth(word) <= width:
				line += " " + word
			default:
				out = append(out, line)
				line = word
			}
		}
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// cutWidth splits s after the longest prefix that fits width columns (at
// least one rune, so it always makes progress).
func cutWidth(s string, width int) (string, string) {
	w := 0
	for i, r := range s {
		rw := visibleWidth(string(r))
		if w+rw > width && i > 0 {
			return s[:i], s[i:]
		}
		w += rw
	}
	return s, ""
}

// launchView draws the form centered on the screen.
func (m Model) launchView() string {
	bw := m.boxWidth()
	if bw > formMaxBoxWidth {
		bw = formMaxBoxWidth
	}
	inner := bw - 4
	f := m.form
	labels, labelW := formLabels()
	valueW := inner - 2 - labelW
	// The placeholder follows the current language even on a form built before
	// the language was chosen.
	f.command.Placeholder = i18n.T("ui.form.command_placeholder")

	row := func(i int, value string) string {
		marker, label := "  ", stLabel
		if f.focus == i {
			marker, label = "❯ ", stTitle
		}
		return stMarker.Render(marker) + label.Render(padRight(labels[i], labelW)) + value
	}
	input := func(in textinput.Model) string {
		in.Width = valueW - 1
		return truncate(in.View(), valueW)
	}

	combo := i18n.T(launch.Templates[f.template].LabelKey)
	lines := []string{
		row(rowTemplate, stDim.Render("‹ ")+stStrong.Render(truncate(combo, valueW-4))+stDim.Render(" ›")),
		row(rowPort, input(f.port)),
		row(rowDir, input(f.dir)),
		row(rowCommand, input(f.command)),
		row(rowKeep, stLabel.Render(truncate(checkbox(f.keep)+" "+i18n.T("ui.form.keep_checkbox"), valueW))),
		"",
		m.previewLine(inner),
	}
	if f.npmNeedsProject() {
		// Same rule as the Enter-time error, shown while the form is open.
		lines = append(lines, stRoot.Render("! "+truncate(i18n.T("ui.form.hint.no_package"), inner-2)))
	}
	if f.keep {
		// Its own line: the command line above is usually already full.
		lines = append(lines, stLabel.Render(truncate(i18n.T("ui.form.keep_note", tildeHome(launch.LogFile(m.form.portNumber()))), inner)))
	}

	switch {
	case f.busy:
		lines = append(lines, "", stMarker.Render(i18n.T("ui.form.starting"))+stDim.Render(i18n.T("ui.form.starting_hint")))
	case f.err != "":
		lines = append(lines, "")
		errLines := wrapText(f.err, inner-2)
		if len(errLines) > maxErrorLines {
			errLines = append(errLines[:maxErrorLines-1], "…")
		}
		for i, l := range errLines {
			prefix := "  "
			if i == 0 {
				prefix = "! "
			}
			lines = append(lines, stDanger.Render(prefix+l))
		}
	}

	footer := stDim.Render(truncate(i18n.T("ui.form.footer"), m.boxWidth()))
	block := strings.Join(append(makeBox(i18n.T("ui.form.title"), stBoxName, lines, bw), "", footer), "\n")
	if m.width > 0 && m.height > 0 {
		return m.fit(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, block))
	}
	return m.fit(block)
}

// previewLine shows exactly what will run, or a hint while the form is
// incomplete.
func (m Model) previewLine(inner int) string {
	spec, ok := m.form.spec()
	if !ok || spec.Command == "" {
		return stDim.Render(truncate(i18n.T("ui.form.preview_hint"), inner))
	}
	text := i18n.T("ui.form.preview", spec.Port, spec.Expanded(), strings.TrimSpace(m.form.dir.Value()))
	return stLabel.Render(truncate(text, inner))
}

func checkbox(on bool) string {
	if on {
		return "[x]"
	}
	return "[ ]"
}
