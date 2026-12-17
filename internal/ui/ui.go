// Package ui renders the terminal interface with Bubble Tea.
package ui

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"openports/internal/i18n"
	"openports/internal/launch"
	"openports/internal/ports"
)

type screen int

const (
	viewList screen = iota
	viewConfirm
	viewLaunch
	viewKeep
)

// Tab indexes, in the same order as the tabs slice.
const (
	tabAll = iota
	tabDev
	tabCritical
	tabInfra
)

// tabDef is a filter tab: the catalog key of the label shown in the tab bar
// and the predicate it applies to every port. Tabs are identified by their
// index, never by their translated label.
type tabDef struct {
	labelKey string
	match    func(ports.Port) bool
}

// label is the tab name in the current language.
func (t tabDef) label() string { return i18n.T(t.labelKey) }

var tabs = []tabDef{
	{"ui.tab.all", func(ports.Port) bool { return true }},
	{"ui.tab.dev", func(p ports.Port) bool { return p.IsDev }},
	{"ui.tab.critical", func(p ports.Port) bool { return p.Risk == ports.RiskCritical }},
	{"ui.tab.infra", func(p ports.Port) bool { return p.Risk == ports.RiskInfra }},
}

// Model holds the TUI state.
type Model struct {
	all      []ports.Port
	selected int
	filter   textinput.Model
	filterOn bool
	tab      int

	screen      screen
	form        launchForm
	launcher    *launch.Launcher
	confirmPort ports.Port

	keepPort   ports.Port
	keepSpec   launch.Spec
	keepTarget bool
	keepBusy   bool

	lastRefresh time.Time
	loading     bool
	errMsg      string
	notice      string // one-line success message, cleared on the next key
	// containerNote says why the container CLI could not be queried, if so.
	containerNote string

	width, height int
}

// New builds the initial model. It opens on the dev tab, which is what
// you are usually hunting for.
func New() Model {
	f := textinput.New()
	f.Placeholder = i18n.T("ui.filter.placeholder")
	f.Prompt = "/ "
	f.PromptStyle = lipgloss.NewStyle().Foreground(colSky)
	f.TextStyle = lipgloss.NewStyle().Foreground(colText)
	f.PlaceholderStyle = lipgloss.NewStyle().Foreground(colOverlay)
	return Model{filter: f, tab: tabDev, form: newLaunchForm(), launcher: launch.New()}
}

// Init loads the first batch of ports and starts the clock tick.
func (m Model) Init() tea.Cmd {
	return tea.Batch(loadPorts, tickCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case portsLoadedMsg:
		m.loading = false
		m.containerNote = ports.ContainerNote()
		// A partial result is still useful: keep the ports and show the error.
		if msg.list != nil {
			m.markLaunched(msg.list)
			m.all = msg.list
			m.lastRefresh = time.Now()
		}
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			m.errMsg = ""
		}
		return m, nil

	case tickMsg:
		return m, tickCmd()

	case killResultMsg:
		if msg.err != nil {
			m.errMsg = i18n.T("ui.err.kill", msg.err.Error())
		} else {
			m.errMsg = ""
		}
		return m, loadPorts

	case containerStopMsg:
		if msg.err != nil {
			m.errMsg = i18n.T("ui.err.stop", msg.err.Error())
		} else {
			m.errMsg = ""
		}
		return m, loadPorts

	case launchResultMsg:
		return m.onLaunchResult(msg)

	case keepResultMsg:
		m.keepBusy = false
		m.screen = viewList
		if msg.err != nil {
			m.notice = ""
			m.errMsg = msg.err.Error()
		} else {
			m.errMsg = ""
			if msg.keep {
				m.notice = i18n.T("ui.notice.keep_on", msg.port, tildeHome(launch.LogFile(msg.port)))
			} else {
				m.notice = i18n.T("ui.notice.keep_off", msg.port)
			}
		}
		return m, loadPorts

	case openResultMsg:
		if msg.err != nil {
			m.errMsg = i18n.T("ui.err.open_dir", msg.err.Error())
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.notice = ""
	if m.filterOn {
		switch key.String() {
		case "esc", "enter":
			m.filterOn = false
			m.filter.Blur()
			m.selected = 0
			return m, nil
		default:
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(key)
			m.selected = 0
			return m, cmd
		}
	}

	switch m.screen {
	case viewLaunch:
		return m.handleLaunchKey(key)

	case viewKeep:
		return m.handleKeepKey(key)

	case viewConfirm:
		switch key.String() {
		case "y", "Y":
			p := m.confirmPort
			m.screen = viewList
			if p.Container != "" {
				return m, stopContainer(p.ContainerCLI, p.Container)
			}
			return m, killPort(p.PID)
		case "n", "N", "esc":
			m.screen = viewList
		}
		return m, nil

	case viewList:
		switch key.String() {
		case "q", "ctrl+c":
			m.Shutdown()
			return m, tea.Quit
		case "n":
			m.openLaunch()
			return m, nil
		case "/":
			m.filterOn = true
			m.filter.Focus()
			return m, nil
		case "r":
			m.loading = true
			return m, loadPorts
		case "s":
			m.toggleLanguage()
		case "d":
			m.tab = tabDev
			m.selected = 0
		case "tab", "right", "l":
			m.nextTab(1)
		case "shift+tab", "left", "h":
			m.nextTab(-1)
		case "1", "2", "3", "4":
			if n := int(key.String()[0] - '1'); n < len(tabs) {
				m.tab = n
				m.selected = 0
			}
		case "esc":
			m.filter.SetValue("")
			m.selected = 0
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "enter":
			if p, ok := m.current(); ok && (p.PID > 0 || p.Container != "") {
				m.screen = viewConfirm
				m.confirmPort = p
			}
		case "e":
			m.openKeepConfirm()
			return m, nil
		case "o":
			if p, ok := m.current(); ok && p.Cwd != "" {
				return m, openDir(p.Cwd)
			}
		}
	}
	return m, nil
}

// openKeepConfirm asks before restarting a launched port in the other mode.
// Ports not started from here only get a notice.
func (m *Model) openKeepConfirm() {
	p, ok := m.current()
	if !ok {
		return
	}
	if !p.Launched {
		m.notice = i18n.T("ui.notice.edit_not_launched")
		return
	}
	spec, ok := m.launcher.SpecOf(p.Port)
	if !ok {
		spec = launch.Spec{Port: p.Port, Dir: p.Cwd, Command: p.Command, Keep: p.Kept}
	}
	m.keepPort = p
	m.keepSpec = spec
	m.keepTarget = !spec.Keep
	m.keepBusy = false
	m.screen = viewKeep
}

func (m Model) handleKeepKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.keepBusy {
		return m, nil
	}
	switch key.String() {
	case "y", "Y":
		m.keepBusy = true
		port, keep, launcher := m.keepPort.Port, m.keepTarget, m.launcher
		return m, func() tea.Msg {
			return keepResultMsg{port: port, keep: keep, err: launcher.SetKeep(port, keep)}
		}
	case "n", "N", "esc":
		m.screen = viewList
		return m, nil
	}
	return m, nil
}

// toggleLanguage flips English and Spanish for the rest of this run only.
// Nothing is written to PORTS_LANG or to any file, so the next start still
// follows the flag and the environment. Everything on screen is translated
// while rendering, so the next View is already in the new language.
func (m *Model) toggleLanguage() {
	next := i18n.EN
	if i18n.Current() == i18n.EN {
		next = i18n.ES
	}
	i18n.Set(next)
	m.notice = i18n.T("ui.notice.lang")
}

// visible returns the ports that pass the current tab, filter and devOnly
// flag, sorted so that ports sharing a project folder stay contiguous.
func (m Model) visible() []ports.Port {
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	tab := tabs[m.tabIndex()]
	out := make([]ports.Port, 0, len(m.all))
	for _, p := range m.all {
		if !tab.match(p) {
			continue
		}
		if query != "" && !matchPort(p, query) {
			continue
		}
		out = append(out, p)
	}

	// Groups that contain a development port come first: that is what the
	// user is usually looking for.
	groupDev := make(map[string]bool, len(out))
	for _, p := range out {
		if p.IsDev {
			groupDev[groupKey(p)] = true
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		ki, kj := groupKey(out[i]), groupKey(out[j])
		if (ki == "") != (kj == "") {
			return kj == "" // the fallback group always goes last
		}
		if groupDev[ki] != groupDev[kj] {
			return groupDev[ki]
		}
		if ki != kj {
			return ki < kj
		}
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].Protocol < out[j].Protocol
	})
	return out
}

// nextTab moves the active tab, wrapping around.
func (m *Model) nextTab(delta int) {
	n := len(tabs)
	m.tab = ((m.tabIndex()+delta)%n + n) % n
	m.selected = 0
}

// tabIndex keeps the active tab inside the slice bounds.
func (m Model) tabIndex() int {
	return clamp(m.tab, 0, len(tabs)-1)
}

// tabCount is how many ports belong to a tab, ignoring the text filter.
func (m Model) tabCount(index int) int {
	if index < 0 || index >= len(tabs) {
		return 0
	}
	count := 0
	for _, p := range m.all {
		if tabs[index].match(p) {
			count++
		}
	}
	return count
}

// homeDir is the current user's home directory.
func homeDir() string {
	return os.Getenv("HOME")
}

// containerGroupKey groups every container port under one header. Project
// keys are absolute paths, so it can never collide with one.
const containerGroupKey = "container:"

// groupKey is the project folder that groups a port. Ports without a
// readable cwd, and those running in the home directory itself, share the
// fallback group key "" so unrelated processes do not fake a project.
func groupKey(p ports.Port) string {
	if p.Container != "" {
		return containerGroupKey
	}
	if p.Cwd == "" || p.Cwd == homeDir() {
		return ""
	}
	return p.Cwd
}

// selectedIndex clamps the cursor to a valid position.
func (m Model) selectedIndex(length int) int {
	if length == 0 {
		return 0
	}
	return clamp(m.selected, 0, length-1)
}

// matchPort reports whether the query matches the port, process or cwd.
func matchPort(p ports.Port, query string) bool {
	return strings.Contains(fmt.Sprint(p.Port), query) ||
		strings.Contains(strings.ToLower(p.Process), query) ||
		strings.Contains(strings.ToLower(p.Container), query) ||
		strings.Contains(strings.ToLower(p.Image), query) ||
		strings.Contains(strings.ToLower(p.Cwd), query)
}

func (m Model) current() (ports.Port, bool) {
	v := m.visible()
	if len(v) == 0 {
		return ports.Port{}, false
	}
	m.selected = clamp(m.selected, 0, len(v)-1)
	return v[m.selected], true
}

func (m *Model) move(delta int) {
	v := m.visible()
	if len(v) == 0 {
		return
	}
	m.selected = clamp(m.selected+delta, 0, len(v)-1)
}

func clamp(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

// Messages and commands.

type portsLoadedMsg struct {
	list []ports.Port
	err  error
}

func loadPorts() tea.Msg {
	list, err := ports.List()
	return portsLoadedMsg{list: list, err: err}
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type killResultMsg struct {
	err error
}

func killPort(pid int) tea.Cmd {
	return func() tea.Msg {
		return killResultMsg{err: ports.Kill(pid)}
	}
}

type containerStopMsg struct {
	err error
}

func stopContainer(cli, name string) tea.Cmd {
	return func() tea.Msg {
		return containerStopMsg{err: ports.StopContainer(cli, name)}
	}
}

type keepResultMsg struct {
	port int
	keep bool
	err  error
}

type openResultMsg struct {
	err error
}

func openDir(path string) tea.Cmd {
	return func() tea.Msg {
		return openResultMsg{err: ports.OpenDir(path)}
	}
}
