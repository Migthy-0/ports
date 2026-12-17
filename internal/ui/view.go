package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"openports/internal/i18n"
	"openports/internal/launch"
	"openports/internal/ports"
	"openports/internal/version"
)

// "Aurora Neon" palette, shared with dev-tui. There is no solid background:
// the terminal's own background shows through, so only the selection and the
// active tab are filled.
var (
	colSky      = lipgloss.Color("#00f5d4")
	colMauve    = lipgloss.Color("#c77dff")
	colLavender = lipgloss.Color("#d8b4fe")
	colBlue     = lipgloss.Color("#38bdf8")
	colGreen    = lipgloss.Color("#4ade80")
	colYellow   = lipgloss.Color("#facc15")
	colPink     = lipgloss.Color("#f472b6")
	colRed      = lipgloss.Color("#f87171")
	colText     = lipgloss.Color("#f1f5f9")
	colSubtext  = lipgloss.Color("#bac8dc")
	colOverlay  = lipgloss.Color("#7888a0")
	colSelBg    = lipgloss.Color("#31264a")
	colTabBg    = lipgloss.Color("#242c44")

	stTitle     = lipgloss.NewStyle().Bold(true).Foreground(colMauve)
	stText      = lipgloss.NewStyle().Foreground(colText)
	stStrong    = lipgloss.NewStyle().Bold(true).Foreground(colText)
	stLabel     = lipgloss.NewStyle().Foreground(colSubtext)
	stCmd       = lipgloss.NewStyle().Foreground(colSubtext)
	stDim       = lipgloss.NewStyle().Foreground(colOverlay)
	stLegend    = stDim
	stPort      = lipgloss.NewStyle().Bold(true).Foreground(colMauve)
	stGroup     = lipgloss.NewStyle().Bold(true).Foreground(colLavender)
	stBand      = lipgloss.NewStyle().Foreground(colOverlay)
	stLaunched  = lipgloss.NewStyle().Bold(true).Foreground(colPink)
	stContainer = lipgloss.NewStyle().Bold(true).Foreground(colSky)
	stKept      = lipgloss.NewStyle().Bold(true).Foreground(colBlue)
	stOk        = lipgloss.NewStyle().Foreground(colGreen)
	stMarker    = lipgloss.NewStyle().Bold(true).Foreground(colPink)
	stDev       = lipgloss.NewStyle().Bold(true).Foreground(colGreen)
	stInfra     = lipgloss.NewStyle().Bold(true).Foreground(colYellow)
	stCrit      = lipgloss.NewStyle().Bold(true).Foreground(colRed)
	stRoot      = lipgloss.NewStyle().Foreground(colYellow)
	stDanger    = lipgloss.NewStyle().Bold(true).Foreground(colRed)
	stTabOn     = lipgloss.NewStyle().Bold(true).Foreground(colMauve).Background(colTabBg)
	stBoxLeft   = lipgloss.NewStyle().Foreground(colSky)
	stBoxRght   = lipgloss.NewStyle().Foreground(colMauve)
	stBoxName   = lipgloss.NewStyle().Bold(true).Foreground(colBlue)
)

// tagID identifies a tag by meaning, independent of the language it is shown
// in. Logic compares tagIDs; only rendering translates them.
type tagID int

const (
	tagNone tagID = iota
	tagDev
	tagCritical
	tagInfra
	tagHere
	tagKept
)

// tagText is the translated tag shown in the rows.
func tagText(t tagID) string {
	switch t {
	case tagDev:
		return i18n.T("ui.tag.dev")
	case tagCritical:
		return i18n.T("ui.tag.critical")
	case tagInfra:
		return i18n.T("ui.tag.infra")
	case tagHere:
		return i18n.T("ui.tag.here")
	case tagKept:
		return i18n.T("ui.tag.kept")
	}
	return ""
}

// tagStyle is the colour of a tag.
func tagStyle(t tagID) lipgloss.Style {
	switch t {
	case tagDev:
		return stDev
	case tagCritical:
		return stCrit
	case tagInfra:
		return stInfra
	case tagHere:
		return stLaunched
	case tagKept:
		return stKept
	}
	return stText
}

// portTags are the status tags of a port, in display order, leaving out the
// one that would be redundant in the active tab (hide).
func portTags(p ports.Port, hide tagID) []tagID {
	var tags []tagID
	if p.Kept {
		tags = append(tags, tagKept)
	} else if p.Launched {
		tags = append(tags, tagHere)
	}
	if p.IsDev && hide != tagDev && p.Container == "" {
		tags = append(tags, tagDev)
	}
	if p.Risk == ports.RiskCritical && hide != tagCritical {
		tags = append(tags, tagCritical)
	}
	if p.Risk == ports.RiskInfra && hide != tagInfra {
		tags = append(tags, tagInfra)
	}
	return tags
}

// splitFormat renders a "%s" template (a catalog text with one placeholder)
// around an already styled value, so word order may differ per language.
func splitFormat(key, value string, text, val lipgloss.Style) string {
	before, after, _ := strings.Cut(i18n.T(key), "%s")
	return text.Render(before) + val.Render(value) + text.Render(after)
}

// maxLabelWidth is the display width of the widest text.
func maxLabelWidth(labels ...string) int {
	w := 0
	for _, l := range labels {
		if lw := visibleWidth(l); lw > w {
			w = lw
		}
	}
	return w
}

const (
	defaultBoxWidth = 96
	minBoxWidth     = 40
	indentWidth     = 2
)

// View renders the whole screen.
func (m Model) View() string {
	switch m.screen {
	case viewConfirm:
		return m.confirmView()
	case viewLaunch:
		return m.launchView()
	case viewKeep:
		return m.keepConfirmView()
	}

	bw := m.boxWidth()
	inner := m.innerWidth()

	status := []string{
		splitFormat("ui.status.refresh", m.elapsedLabel(), stLabel, stStrong) + stDim.Render(i18n.T("ui.status.manual")),
		stLabel.Render(i18n.T("ui.status.filter")) + m.filterText(),
	}
	if m.containerNote != "" {
		status = append(status, stDim.Render(i18n.T("ui.status.containers", m.containerNote)))
	}
	if m.errMsg != "" {
		status = append(status, stDanger.Render("! "+m.errMsg))
	}
	if m.notice != "" {
		status = append(status, stOk.Render(truncate(m.notice, inner)))
	}

	var lines []string
	lines = append(lines, indent(m.tabsLine(bw)), "")
	lines = append(lines, indentAll(makeBox(i18n.T("ui.title", version.String()), stTitle, status, bw))...)
	lines = append(lines, "")
	lines = append(lines, indentAll(makeBox(i18n.T("ui.box.ports"), stBoxName, m.listLines(inner), bw))...)
	if legend := m.legendLine(inner); legend != "" {
		lines = append(lines, indent(legend))
	}
	lines = append(lines, indent(m.footerLine(bw)))
	return m.fit(strings.Join(lines, "\n"))
}

func indent(line string) string { return strings.Repeat(" ", indentWidth) + line }

func indentAll(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = indent(l)
	}
	return out
}

// gradient colours each character of text on a straight line between two
// RGB colours, like the borders of dev-tui.
func gradient(text string, c1, c2 [3]int) string {
	runes := []rune(text)
	var b strings.Builder
	for i, r := range runes {
		t := 0.0
		if len(runes) > 1 {
			t = float64(i) / float64(len(runes)-1)
		}
		hex := fmt.Sprintf("#%02x%02x%02x",
			int(float64(c1[0])+float64(c2[0]-c1[0])*t),
			int(float64(c1[1])+float64(c2[1]-c1[1])*t),
			int(float64(c1[2])+float64(c2[2]-c1[2])*t))
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render(string(r)))
	}
	return b.String()
}

// makeBox draws a rounded box of exactly width columns: mint left border,
// mauve right border, gradient top and bottom, and the title set into the top
// edge. Every content line is cut or padded to fit.
func makeBox(title string, titleStyle lipgloss.Style, lines []string, width int) []string {
	title = truncate(title, width-6)
	fill := width - visibleWidth(title) - 5
	if fill < 1 {
		fill = 1
	}
	out := []string{
		stBoxLeft.Render("╭─ ") + titleStyle.Render(title) + " " +
			gradient(strings.Repeat("─", fill)+"╮", [3]int{100, 185, 234}, [3]int{199, 125, 255}),
	}
	content := width - 4
	for _, l := range lines {
		out = append(out, stBoxLeft.Render("│")+" "+padRight(truncate(l, content), content)+" "+stBoxRght.Render("│"))
	}
	out = append(out, gradient("╰"+strings.Repeat("─", width-2)+"╯", [3]int{0, 245, 212}, [3]int{199, 125, 255}))
	return out
}

// fit is a safety net: no line may ever escape the terminal width, whatever
// the font does with our glyphs.
func (m Model) fit(out string) string {
	if m.width <= 0 {
		return out
	}
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if visibleWidth(line) > m.width {
			lines[i] = truncate(line, m.width)
		}
	}
	return strings.Join(lines, "\n")
}

// boxWidth is the total width of a box, leaving room for the left indent and
// the same margin on the right.
func (m Model) boxWidth() int {
	w := m.width
	if w <= 0 {
		return defaultBoxWidth
	}
	w -= 2 * indentWidth
	if w < minBoxWidth {
		w = minBoxWidth
	}
	return w
}

// innerWidth is the usable text width inside a box.
func (m Model) innerWidth() int {
	w := m.boxWidth() - 4 // 2 border columns + 2 padding columns
	if w < 24 {
		w = 24
	}
	return w
}

func (m Model) elapsedLabel() string {
	if m.lastRefresh.IsZero() {
		return "—"
	}
	return formatAgo(time.Since(m.lastRefresh))
}

func formatAgo(d time.Duration) string {
	total := int(d.Seconds())
	if total < 60 {
		return fmt.Sprintf("%ds", total)
	}
	return fmt.Sprintf("%dm %ds", total/60, total%60)
}

func (m Model) filterText() string {
	if m.filterOn || m.filter.Value() != "" {
		f := m.filter
		f.Placeholder = i18n.T("ui.filter.placeholder")
		return f.View()
	}
	return stDim.Render(i18n.T("ui.status.filter_hint"))
}

// tabsLine renders the tabs as dev-tui does: the active one is a filled pill,
// the others are plain "number: name" labels.
func (m Model) tabsLine(width int) string {
	var b strings.Builder
	for i, tab := range tabs {
		count := m.tabCount(i)
		if i == m.tab {
			b.WriteString(stTabOn.Render(fmt.Sprintf(" ● %s %d ", tab.label(), count)))
		} else {
			b.WriteString(stDim.Render(fmt.Sprintf(" %d: %s %d ", i+1, tab.label(), count)))
		}
		if i < len(tabs)-1 {
			b.WriteString(stDim.Render("│"))
		}
	}
	return truncate(b.String(), width)
}

// legendLine explains the tags, so the symbols mean something to anyone
// reading the screen. It only mentions the tags that are actually visible.
func (m Model) legendLine(inner int) string {
	hide := m.hideTag()
	seen := map[tagID]bool{}
	clis := map[string]bool{}
	for _, p := range m.visible() {
		if p.Container != "" {
			clis[p.ContainerCLI] = true
		}
		for _, t := range portTags(p, hide) {
			seen[t] = true
		}
	}

	legendKeys := map[tagID]string{
		tagHere:     "ui.legend.here",
		tagKept:     "ui.legend.kept",
		tagDev:      "ui.legend.dev",
		tagInfra:    "ui.legend.infra",
		tagCritical: "ui.legend.critical",
	}
	entry := func(t tagID) string {
		return tagStyle(t).Render(tagText(t)) + stLegend.Render(i18n.T(legendKeys[t]))
	}

	var parts []string
	for _, t := range []tagID{tagHere, tagKept} {
		if seen[t] {
			parts = append(parts, entry(t))
		}
	}
	for _, cli := range []string{"docker", "podman"} {
		if clis[cli] {
			parts = append(parts, stContainer.Render(cli)+stLegend.Render(i18n.T("ui.legend.container", cli)))
		}
	}
	for _, t := range []tagID{tagDev, tagInfra, tagCritical} {
		if seen[t] {
			parts = append(parts, entry(t))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return truncate("  "+strings.Join(parts, stLegend.Render("  ·  ")), inner)
}

func (m Model) footerLine(width int) string {
	return stDim.Render(truncate(i18n.T("ui.footer.list"), width))
}

// hideTag is the tag that would be redundant inside the active tab:
// everything in the dev tab is dev, everything in the critical tab is
// critical, and so on.
func (m Model) hideTag() tagID {
	switch m.tabIndex() {
	case tabDev:
		return tagDev
	case tabCritical:
		return tagCritical
	case tabInfra:
		return tagInfra
	default:
		return tagNone
	}
}

// listBudget is how many lines the list may use so the screen never overflows.
func (m Model) listBudget() int {
	if m.height <= 0 {
		return 60
	}
	// tabs, blank, status box (4), blank, list box borders (2), legend, footer
	chrome := 1 + 1 + 4 + 1 + 2 + 1 + 1
	if m.errMsg != "" {
		chrome++
	}
	if m.notice != "" {
		chrome++
	}
	if m.containerNote != "" {
		chrome++
	}
	budget := m.height - chrome
	if budget < 3 {
		budget = 3
	}
	return budget
}

type displayLine struct {
	text  string
	index int // position in the visible list, or -1 for a group header
}

func (m Model) listLines(inner int) []string {
	if m.loading && len(m.all) == 0 {
		return []string{stDim.Render(i18n.T("ui.list.loading"))}
	}

	visible := m.visible()
	if len(visible) == 0 {
		return []string{stLegend.Render(i18n.T("ui.list.empty"))}
	}

	selected := m.selectedIndex(len(visible))
	hideTag := m.hideTag()

	// Split the visible ports into contiguous groups so each project renders
	// as its own little table.
	type portGroup struct {
		key   string
		first int // index in visible of its first port
		ports []ports.Port
	}
	var groups []portGroup
	for i, p := range visible {
		key := groupKey(p)
		if len(groups) == 0 || groups[len(groups)-1].key != key {
			groups = append(groups, portGroup{key: key, first: i})
		}
		g := &groups[len(groups)-1]
		g.ports = append(g.ports, p)
	}

	all := []displayLine{
		{text: tableHeader(inner), index: -1},
		{text: "", index: -1},
	}
	for gi, g := range groups {
		if gi > 0 {
			all = append(all, displayLine{text: "", index: -1})
		}
		all = append(all, displayLine{text: groupHeader(g.ports[0], len(g.ports), inner), index: -1})
		for j, p := range g.ports {
			index := g.first + j
			all = append(all, displayLine{text: dataRow(p, index == selected, hideTag, inner), index: index})
		}
	}

	offset := 0
	if budget := m.listBudget(); len(all) > budget {
		for i, l := range all {
			if l.index == selected {
				if i >= budget {
					offset = i - budget + 1
				}
				break
			}
		}
		// Keep the group header in view when it is close to the window.
		head := offset
		for head > 0 && all[head].index != -1 {
			head--
		}
		if offset-head < 3 && offset-head > 0 {
			offset = head
		}
		all = all[offset:]
		if len(all) > budget {
			all = all[:budget]
		}
	}

	out := make([]string, 0, len(all))
	for _, l := range all {
		out = append(out, l.text)
	}
	return out
}

// tableHeader is the single column legend shown above the list.
func tableHeader(inner int) string {
	processW, commandW, tagsW := columnWidths(inner)

	line := "  " + padRight(truncate(i18n.T("ui.table.port"), 10), 10) + " " +
		padRight(truncate(i18n.T("ui.table.process"), processW), processW)
	if commandW > 0 {
		line += " " + padRight(truncate(i18n.T("ui.table.command"), commandW), commandW)
	}
	line += " " + padLeft(truncate(i18n.T("ui.table.pid"), 8), 8) + " " + padRight("", tagsW)

	return stDim.Render(padRight(truncate(line, inner), inner))
}

// groupHeader is the title of a project table: name, path and count.
func groupHeader(p ports.Port, count int, inner int) string {
	key := groupKey(p)
	name := i18n.T("ui.group.no_project")
	pathLabel := ""

	if p.Container != "" {
		name = i18n.T("ui.group.containers")
	} else if key != "" {
		name = filepath.Base(key)
		if key == "/" {
			name, pathLabel = "/", i18n.T("ui.group.system_root")
		} else {
			pathLabel = tildeHome(key)
		}
		if pathLabel == name {
			pathLabel = ""
		}
	}

	// Long project paths are not the point; the process name is. Cap the path
	// so it never eats the whole line.
	if pathLabel != "" {
		maxPath := inner/2 - len(name) - 6
		if maxPath < 12 {
			maxPath = 12
		}
		pathLabel = truncate(pathLabel, maxPath)
	}

	left := stGroup.Render("▸ " + name)
	if pathLabel != "" {
		left += "  " + stBand.Render(pathLabel)
	}

	badge := i18n.T("ui.group.count_many", count)
	if count == 1 {
		badge = i18n.T("ui.group.count_one")
	}
	gap := inner - visibleWidth(left) - visibleWidth(badge)
	if gap < 0 {
		gap = 0
		left = truncate(left, inner-visibleWidth(badge))
	}
	return padRight(left+strings.Repeat(" ", gap)+stBand.Render(badge), inner)
}

type segment struct {
	text  string
	style lipgloss.Style
}

// columnWidths splits the row into the fixed columns and the flexible
// command column, shrinking gracefully on narrow terminals.
func columnWidths(inner int) (processW, commandW, tagsW int) {
	processW = 20
	switch {
	case inner < 66:
		processW = 10
	case inner < 74:
		processW = 12
	case inner < 88:
		processW = 16
	}

	tagsW = 12
	if inner < 70 {
		tagsW = 8
	}

	// marker(2) port(10) gap(1) process gap(1) command gap(1) pid(8) gap(1) tags
	fixed := 2 + 10 + 1 + processW + 1 + 1 + 8 + 1 + tagsW
	commandW = inner - fixed
	if commandW < 5 {
		commandW = 0
	}
	return processW, commandW, tagsW
}

// dataRow draws one port. The selected row gets the purple fill and the pink
// pointer; the others have no background at all.
func dataRow(p ports.Port, selected bool, hideTag tagID, inner int) string {
	processW, commandW, tagsW := columnWidths(inner)

	marker := "  "
	if selected {
		marker = "❯ "
	}

	pid := "—"
	if p.PID > 0 {
		pid = fmt.Sprintf("%d", p.PID)
	}

	var tags []string
	if p.Container != "" && p.ContainerCLI != "" {
		tags = append(tags, stContainer.Render(p.ContainerCLI))
	}
	for _, t := range portTags(p, hideTag) {
		tags = append(tags, tagStyle(t).Render(tagText(t)))
	}
	tagStr := strings.Join(tags, " ")

	name := stText
	if selected {
		name = stStrong
	}

	command := p.Command
	if p.Container != "" {
		command = i18n.T("ui.row.image", p.Image)
	}

	segs := []segment{
		{marker, stMarker},
		{padRight(fmt.Sprintf("%d/%s", p.Port, p.Protocol), 10), stPort},
		{" ", stText},
		{padRight(truncate(processLabel(p), processW), processW), name},
	}
	if commandW > 0 {
		segs = append(segs,
			segment{" ", stText},
			segment{padRight(truncate(command, commandW), commandW), stCmd},
		)
	}
	segs = append(segs,
		segment{" ", stText},
		segment{padLeft(truncate(pid, 8), 8), stCmd},
		segment{" ", stText},
	)

	var b strings.Builder
	total := 0
	for _, s := range segs {
		st := s.style
		if selected {
			st = st.Background(colSelBg)
		}
		b.WriteString(st.Render(s.text))
		total += visibleWidth(s.text)
	}

	// Tags carry their own colour, so they are rendered first and the
	// selection fill is put behind them afterwards.
	tagCell := padLeft(truncate(tagStr, tagsW), tagsW)
	if selected {
		tagCell = fillBG(tagCell, colSelBg)
	}
	b.WriteString(tagCell)
	total += tagsW

	if total < inner {
		filler := strings.Repeat(" ", inner-total)
		if selected {
			filler = lipgloss.NewStyle().Background(colSelBg).Render(filler)
		}
		b.WriteString(filler)
	}
	out := b.String()
	if total > inner {
		// Extremely narrow terminals: never let a row break the box.
		return truncate(out, inner)
	}
	return out
}

// fillBG puts a background behind text that already carries its own
// foreground colours: each reset inside it re-asserts the background.
func fillBG(s string, c lipgloss.TerminalColor) string {
	probe := lipgloss.NewStyle().Background(c).Render("\x01")
	i := strings.IndexByte(probe, 1)
	if i <= 0 {
		return s
	}
	seq := probe[:i]
	return seq + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+seq) + "\x1b[0m"
}

func (m Model) confirmView() string {
	p := m.confirmPort
	if p.Container != "" {
		return m.containerConfirmView()
	}
	bw := m.boxWidth()
	if bw > 70 {
		bw = 70
	}
	inner := bw - 4

	// The label column is as wide as the widest label plus a gap column.
	lProcess, lPID, lPort := i18n.T("ui.confirm.kill.process"), i18n.T("ui.confirm.kill.pid"), i18n.T("ui.confirm.kill.port")
	lCommand, lDir := i18n.T("ui.confirm.kill.command"), i18n.T("ui.confirm.kill.dir")
	lService, lRisk := i18n.T("ui.confirm.kill.service"), i18n.T("ui.confirm.kill.risk")
	labelW := maxLabelWidth(lProcess, lPID, lPort, lCommand, lDir, lService, lRisk) + 1
	kv := func(k, v string) string {
		return stLabel.Render(padLeft(k, labelW)) + "  " + stText.Render(truncate(v, inner-labelW-2))
	}

	lines := []string{
		kv(lProcess, processLabel(p)),
		kv(lPID, fmt.Sprint(p.PID)),
		kv(lPort, fmt.Sprintf("%d %s", p.Port, p.Protocol)),
	}
	if p.Command != "" {
		lines = append(lines, kv(lCommand, p.Command))
	}
	if p.Cwd != "" {
		lines = append(lines, kv(lDir, tildeHome(p.Cwd)))
	}
	if p.Unit != "" {
		lines = append(lines, kv(lService, p.Unit))
	}
	if p.Risk != ports.RiskNone {
		lines = append(lines, kv(lRisk, riskLabel(p)))
	}

	// The warning grows with the consequence of stopping the process.
	switch {
	case p.Risk == ports.RiskCritical:
		service := i18n.T("ui.confirm.kill.service_generic")
		if p.Unit != "" {
			service = i18n.T("ui.confirm.kill.service_named", p.Unit)
		}
		lines = append(lines, "", stDanger.Render("! "+i18n.T("ui.confirm.kill.warn_critical", service)))
	case p.Risk == ports.RiskInfra:
		lines = append(lines, "", stRoot.Render("! "+i18n.T("ui.confirm.kill.warn_infra")))
	case !p.IsMine:
		lines = append(lines, "", stRoot.Render("! "+i18n.T("ui.confirm.kill.warn_other_user")))
	}

	confirmLabel := i18n.T("ui.confirm.kill.yes")
	if p.Risk == ports.RiskCritical {
		confirmLabel = i18n.T("ui.confirm.kill.yes_critical")
	}
	lines = append(lines,
		"",
		stDanger.Render(confirmLabel)+"   "+stDim.Render(i18n.T("ui.confirm.cancel")),
		stDim.Render(i18n.T("ui.confirm.kill.note")),
	)

	box := strings.Join(makeBox(i18n.T("ui.confirm.kill.title"), stDanger, lines, bw), "\n")
	if m.width > 0 && m.height > 0 {
		return m.fit(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box))
	}
	return m.fit(box)
}

// containerConfirmView asks before stopping a container with its own CLI,
// showing the exact command that will run.
func (m Model) containerConfirmView() string {
	p := m.confirmPort
	bw := m.boxWidth()
	if bw > 70 {
		bw = 70
	}
	inner := bw - 4

	lContainer, lImage := i18n.T("ui.confirm.stop.container"), i18n.T("ui.confirm.stop.image")
	lPort, lCommand := i18n.T("ui.confirm.stop.port"), i18n.T("ui.confirm.stop.command")
	labelW := maxLabelWidth(lContainer, lImage, lPort, lCommand)
	kv := func(k, v string) string {
		return stLabel.Render(padLeft(k, labelW)) + "  " + stText.Render(truncate(v, inner-labelW-2))
	}
	lines := []string{
		kv(lContainer, p.Container),
		kv(lImage, p.Image),
		kv(lPort, fmt.Sprintf("%d %s", p.Port, p.Protocol)),
		kv(lCommand, p.ContainerCLI+" stop "+p.Container),
		"",
		stDanger.Render(i18n.T("ui.confirm.stop.yes")) + "   " + stDim.Render(i18n.T("ui.confirm.cancel")),
		stDim.Render(truncate(i18n.T("ui.confirm.stop.note", p.ContainerCLI), inner)),
	}

	box := strings.Join(makeBox(i18n.T("ui.confirm.stop.title"), stDanger, lines, bw), "\n")
	if m.width > 0 && m.height > 0 {
		return m.fit(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box))
	}
	return m.fit(box)
}

// keepConfirmView asks before restarting a launched port with the other
// closing mode, spelling out both the change and the restart it needs.
func (m Model) keepConfirmView() string {
	p := m.keepPort
	spec := m.keepSpec
	if spec.Port == 0 {
		spec.Port = p.Port
	}
	if spec.Command == "" {
		spec.Command = p.Command
	}
	if spec.Dir == "" {
		spec.Dir = p.Cwd
	}
	bw := m.boxWidth()
	if bw > defaultBoxWidth {
		bw = defaultBoxWidth
	}
	inner := bw - 4

	lPort, lCommand, lDir := i18n.T("ui.confirm.kill.port"), i18n.T("ui.confirm.kill.command"), i18n.T("ui.confirm.kill.dir")
	labelW := maxLabelWidth(lPort, lCommand, lDir) + 1
	kv := func(k, v string) string {
		return stLabel.Render(padLeft(k, labelW)) + "  " + stText.Render(truncate(v, inner-labelW-2))
	}

	lines := []string{kv(lPort, fmt.Sprintf("%d %s", spec.Port, p.Protocol))}
	if spec.Command != "" {
		lines = append(lines, kv(lCommand, spec.Command))
	}
	if spec.Dir != "" {
		lines = append(lines, kv(lDir, tildeHome(spec.Dir)))
	}

	changeKey := "ui.keep.change_on"
	if !m.keepTarget {
		changeKey = "ui.keep.change_off"
	}
	lines = append(lines, "", stStrong.Render(truncate(i18n.T(changeKey), inner)))
	if m.keepTarget {
		lines = append(lines, stLabel.Render(truncate(i18n.T("ui.keep.log", tildeHome(launch.LogFile(spec.Port))), inner)))
	}
	warnLines := wrapText(i18n.T("ui.keep.warning"), inner-2)
	for i, w := range warnLines {
		prefix := "  "
		if i == 0 {
			prefix = "! "
		}
		lines = append(lines, stRoot.Render(prefix+w))
	}
	if m.keepBusy {
		lines = append(lines, "", stMarker.Render(truncate(i18n.T("ui.keep.busy"), inner)))
	} else {
		lines = append(lines, "", stDanger.Render(i18n.T("ui.keep.yes"))+"   "+stDim.Render(i18n.T("ui.confirm.cancel")))
	}

	box := strings.Join(makeBox(i18n.T("ui.keep.title"), stRoot, lines, bw), "\n")
	if m.width > 0 && m.height > 0 {
		return m.fit(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box))
	}
	return m.fit(box)
}

// processLabel names a process, or says honestly that we could not read it
// (root-owned on Linux, vanished or protected on Windows).
func processLabel(p ports.Port) string {
	if p.Container != "" {
		return p.Container
	}
	if p.Process == "" {
		return i18n.T("ui.process.unidentified")
	}
	return p.Process
}

// riskLabel is the human explanation of the risk tier.
func riskLabel(p ports.Port) string {
	switch p.Risk {
	case ports.RiskCritical:
		return i18n.T("ui.confirm.kill.risk_critical", p.RiskReason)
	case ports.RiskInfra:
		return i18n.T("ui.confirm.kill.risk_infra", p.RiskReason)
	default:
		return i18n.T("ui.confirm.kill.risk_safe")
	}
}

// tildeHome shortens paths under the user's home directory.
func tildeHome(path string) string {
	home := homeDir()
	if home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+"/") {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

// visibleWidth is the display width of a string, ignoring ANSI escapes.
func visibleWidth(s string) int {
	w := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			continue
		}
		w += runewidth.RuneWidth(r)
	}
	return w
}

// truncate cuts s to at most width display columns, keeping ANSI escapes
// intact and marking the cut with an ellipsis.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if visibleWidth(s) <= width {
		return s
	}

	var b strings.Builder
	w := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			b.WriteRune(r)
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			b.WriteRune(r)
			continue
		}
		rw := runewidth.RuneWidth(r)
		if w+rw > width-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteString("…")
	b.WriteString("\x1b[0m")
	return b.String()
}

func padRight(s string, width int) string {
	if w := visibleWidth(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func padLeft(s string, width int) string {
	if w := visibleWidth(s); w < width {
		return strings.Repeat(" ", width-w) + s
	}
	return s
}
