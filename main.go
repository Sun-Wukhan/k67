package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ---- Sifu, the cat: chunky, simple, renders anywhere ----
// K9s brought a dog. K67 brought a cat, and the cat is a master.
// His name is Sifu. He talks, in a speech bubble, and while he is
// thinking the slash spins: / - \ |
var spinFrames = []string{"/", "-", "\\", "|"}

func spinFrame(i int) string {
	return spinFrames[((i%len(spinFrames))+len(spinFrames))%len(spinFrames)]
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(140*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// cat draws Sifu. frame animates his mouth while he talks:
// even frames mouth closed ( o.o ), odd frames mouth open ( oωo ).
func cat(state string, stern bool) string { return catFrame(state, stern, 0) }

func catFrame(state string, stern bool, frame int) string {
	if stern {
		return ""
	}
	face := "( o.o )"
	if frame%2 == 1 {
		face = "( oωo )" // talking
	}
	switch state {
	case "dizzy":
		face = "( @.@ )"
		if frame%2 == 1 {
			face = "( @ω@ )"
		}
	case "sleepy":
		face = "( -.- ) zZ"
	case "alarmed":
		face = "( O.O )"
		if frame%2 == 1 {
			face = "( OωO )"
		}
	}
	return " /\\_/\\\n" + face + "\n > ^ <"
}

// sifuSays is Sifu's spoken line for the current situation.
// Wisdom first, joke second, never instead of the facts.
func sifuSays(state string, r Row) string {
	switch state {
	case "dizzy":
		if strings.Contains(r.Status, "OOM") {
			return "It ate beyond its bowl. Again. We shall speak of memory limits."
		}
		return "Again it falls. Again we watch. A crash loop is a lesson repeated until learned."
	case "alarmed":
		return "Ears up. Something in this cluster needs a human, now."
	case "sleepy":
		return "No pods to watch. A master rests, but keeps one eye open."
	case "happy-ish":
		if r.Status == "Pending" {
			return "No node will take it. Even a cat refuses a sofa with no room."
		}
		if strings.Contains(r.Status, "ImagePull") {
			return "The image is not where the cluster believes it is. Check the tag, young one."
		}
		return "Mostly purring. One or two wobbles remain. Patience."
	default:
		return "Patience. A healthy cluster needs no hero, only a witness."
	}
}

// sifuBubble renders Sifu talking: cat (wearing the theme's
// costume), speech bubble typing itself out, and the selected
// spinner turning while he thinks (the Ask panel uses thinking).
func sifuBubble(state string, frame int, line string, thinking bool, t theme, revealN, spinnerSet, themeIdx int) string {
	spin := ""
	if thinking {
		spin = "  " + spinnerFrame(spinnerSet, frame) + " Sifu is thinking…"
	}
	bubble := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(t.border)).Padding(0, 1).
		Render("Sifu says: " + revealText(line, revealN) + spin)
	catSide := lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent)).Render(catFrame(state, t.stern, frame))
	if c := costume(themeIdx); c != "" && !t.stern {
		catSide = lipgloss.JoinVertical(lipgloss.Center, catSide,
			lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted)).Render(c))
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, catSide, "  ", bubble)
}

func catState(rows []Row, cursor int) string {
	if len(rows) == 0 {
		return "sleepy"
	}
	r := rows[cursor]
	if strings.Contains(r.Status, "CrashLoop") || strings.Contains(r.Status, "OOM") {
		return "dizzy"
	}
	for _, x := range rows {
		if x.Status != "Running" && x.Status != "Available" && x.Status != "Ready" {
			return "happy-ish"
		}
	}
	return "happy"
}

// ---- Themes ----
type theme struct {
	name, bg, border, text, muted, accent, sel string
	stern                                      bool
}

var themes = []theme{
	{name: "Cat Café", border: "#c98aa6", text: "#fff0f4", muted: "#d8b4c2", accent: "#ffafcc", sel: "#4a2c3a"},
	{name: "Moonlight Cat", border: "#8b7bb8", text: "#f2edff", muted: "#b8add6", accent: "#ffb86b", sel: "#3d3358"},
	{name: "Space Cat", border: "#5f7adb", text: "#eaf0ff", muted: "#a8b6e0", accent: "#8ce99a", sel: "#27345e"},
	{name: "Stern Mode", border: "#666666", text: "#e8e8e8", muted: "#9a9a9a", accent: "#e8e8e8", sel: "#2c2c2c", stern: true},
}

var views = []string{"pods", "deployments", "services", "nodes", "events"}

type model struct {
	provider Provider
	view     int
	rows     []Row
	cursor   int
	top      int // first visible row: the list renders a window, not everything
	theme    int
	mode     string // list | ask | logs | confirm | help | filter
	diag     Diagnosis
	logs     []string
	toast    string
	filter   string
	typing   bool
	// confirm state
	confirmText   string
	confirmAction func() string
	scaleTarget   string
	scaleFrom     int
	scaleTo       int
	spin          int
	spinnerSet    int
	speechLine    string
	speechN       int
	purrs         int
	// LLM (v0.4)
	llm        LLMProvider
	llmNote    string
	askPayload string
	llmAnswer  string
	llmErr     string
	thinking   bool
	w, h       int
}

type llmMsg struct {
	text string
	err  error
}

func llmCmd(p LLMProvider, payload string) tea.Cmd {
	return func() tea.Msg {
		text, err := p.Complete(context.Background(), llmSystemPrompt, askQuestion+"\n\n"+payload)
		return llmMsg{text: text, err: err}
	}
}

func initialModel(p Provider) model {
	m := model{provider: p, mode: "list", speechN: 10000, purrs: loadPurrs()}
	m.llm, m.llmNote = NewLLM(LoadLLMConfig())
	m.reload()
	return m
}

func (m *model) reload() {
	m.rows = m.provider.Rows(views[m.view])
	if m.cursor >= len(m.rows) {
		m.cursor = 0
	}
	m.clampTop()
}

func (m model) Init() tea.Cmd { return tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case llmMsg:
		m.thinking = false
		if msg.err != nil {
			m.llmErr = msg.err.Error()
		} else {
			m.llmAnswer = msg.text
		}
		return m, nil
	case tickMsg:
		m.spin++
		// Typewriter: if Sifu's line changed, start typing it again.
		if rows := m.visibleRows(); len(rows) > 0 {
			line := sifuSays(catState(rows, m.cursor), rows[m.cursor])
			if line != m.speechLine {
				m.speechLine, m.speechN = line, 0
			} else if m.speechN < len([]rune(line)) {
				m.speechN += 4
			}
		}
		return m, tick()
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.clampTop()
	case tea.KeyMsg:
		if m.typing { // filter input
			switch msg.String() {
			case "enter", "esc":
				m.typing = false
			case "backspace":
				if len(m.filter) > 0 {
					m.filter = m.filter[:len(m.filter)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.filter += msg.String()
				}
				if m.filter == "dog" { // Sifu heard that.
					m.typing, m.filter = false, ""
					m.toast = "Sifu: *hiss* … he composes himself. Nothing happened."
				}
			}
			m.cursor = 0
			m.top = 0
			m.clampTop()
			return m, nil
		}
		if m.mode == "askpreview" {
			if msg.String() == "enter" && m.llm != nil {
				m.mode, m.thinking = "ask", true
				m.llmAnswer, m.llmErr = "", ""
				return m, llmCmd(m.llm, m.askPayload)
			}
			m.mode = "ask" // declined: local playbook only, nothing sent
			return m, nil
		}
		if m.mode == "confirm" {
			if msg.String() == "y" && m.confirmAction != nil {
				m.toast = m.confirmAction()
				m.mode = "list"
				m.reload()
			} else {
				m.mode = "list"
				m.toast = "Cancelled. Nothing happened. The cat respects that."
			}
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			m.clampTop()
		case "down", "j":
			if m.cursor < len(m.visibleRows())-1 {
				m.cursor++
			}
			m.clampTop()
		case "pgdown":
			m.cursor += m.pageSize()
			if max := len(m.visibleRows()) - 1; m.cursor > max {
				m.cursor = max
			}
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.clampTop()
		case "pgup":
			m.cursor -= m.pageSize()
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.clampTop()
		case "home", "g":
			m.cursor = 0
			m.clampTop()
		case "end", "G":
			m.cursor = len(m.visibleRows()) - 1
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.clampTop()
		case "1", "2", "3", "4", "5":
			m.view = int(msg.String()[0] - '1')
			m.cursor = 0
			m.top = 0
			m.mode = "list"
			m.reload()
		case "/":
			m.typing = true
			m.filter = ""
		case "t":
			m.theme = (m.theme + 1) % len(themes)
			m.clampTop() // Stern is compact: the page size changes with the theme
		case "v": // spinner zoo
			m.spinnerSet = (m.spinnerSet + 1) % len(spinners)
			m.toast = "Spinner: " + spinnerName(m.spinnerSet) + ". Sifu approves."
		case "p": // pet Sifu
			m.purrs = petSifu()
			m.toast = fmt.Sprintf("You pet Sifu. He allows it. Purrs: %d", m.purrs)
		case "m": // meow
			m.toast = "Sifu: Meow. (Translation: the cluster can wait four seconds.)"
		case "a":
			if len(m.visibleRows()) > 0 {
				r := m.visibleRows()[m.cursor]
				m.logs = RedactLines(m.provider.LogsFor(r))
				m.diag = Diagnose(r, m.logs)
				m.askPayload = BuildAskContext(r, m.logs, m.diag)
				m.llmAnswer, m.llmErr = "", ""
				if m.llm != nil {
					m.mode = "askpreview" // show exactly what will be sent first
				} else {
					m.mode = "ask"
				}
			}
		case "l":
			if len(m.visibleRows()) > 0 {
				m.logs = RedactLines(m.provider.LogsFor(m.visibleRows()[m.cursor]))
				m.mode = "logs"
			}
		case "s": // scale preview (deployments)
			if views[m.view] == "deployments" && len(m.visibleRows()) > 0 {
				r := m.visibleRows()[m.cursor]
				from := 3
				fmt.Sscanf(r.Ready, "%d/%d", new(int), &from)
				m.scaleTarget, m.scaleFrom, m.scaleTo = r.Name, from, from+2
				m.confirmText = fmt.Sprintf("scale deployment/%s  replicas: %d -> %d", r.Name, from, from+2)
				target, to := r.Name, from+2
				m.confirmAction = func() string { return m.provider.Scale(target, to) }
				m.mode = "confirm"
			}
		case "x": // delete pod preview
			if views[m.view] == "pods" && len(m.visibleRows()) > 0 {
				r := m.visibleRows()[m.cursor]
				m.confirmText = "delete pod/" + r.Name + "  (it will be recreated by its controller, if it has one)"
				name := r.Name
				m.confirmAction = func() string { return m.provider.DeletePod(name) }
				m.mode = "confirm"
			}
		case "?":
			m.mode = "help"
		case "esc":
			m.mode = "list"
			m.filter = ""
			m.clampTop()
		}
	}
	return m, nil
}

func (m model) visibleRows() []Row {
	if m.filter == "" {
		return m.rows
	}
	var out []Row
	for _, r := range m.rows {
		if strings.Contains(strings.ToLower(r.Name+r.Status), strings.ToLower(m.filter)) {
			out = append(out, r)
		}
	}
	return out
}

// compact reports whether the tall header (Sifu's speech bubble) must
// collapse to a single title line: Stern Mode has no cat to show, and
// a short terminal — an editor's integrated panel, say — cannot
// afford the bubble's six lines.
func (m model) compact() bool {
	return themes[m.theme].stern || (m.h > 0 && m.h < 24)
}

// pageSize is how many list rows fit on screen at once. The frame's
// chrome is reserved first: border and padding, the header (bubble in
// normal mode, one line in compact), the separator, the table header,
// and the summary/footer block. Unknown height (before the first
// resize, and in --once mode) means everything fits: print all rows.
func (m model) pageSize() int {
	if m.h <= 0 {
		return 1 << 30
	}
	reserve := 19
	if m.compact() {
		reserve = 14
	}
	if n := m.h - reserve; n >= 1 {
		return n
	}
	return 1
}

// window returns the [start, end) slice of n rows to render: the
// stored scroll offset corrected so it stays in range and the cursor
// row is always inside the window.
func (m model) window(n int) (int, int) {
	ps := m.pageSize()
	top := m.top
	if maxTop := n - ps; top > maxTop {
		top = maxTop
	}
	if top < 0 {
		top = 0
	}
	if m.cursor < top {
		top = m.cursor
	}
	if m.cursor >= top+ps {
		top = m.cursor - ps + 1
	}
	end := top + ps
	if end > n {
		end = n
	}
	return top, end
}

// clampTop stores the corrected scroll offset after any cursor move,
// view switch, filter change, reload or resize, so the cursor can
// never wander into rows that are not on screen.
func (m *model) clampTop() {
	rows := len(m.visibleRows())
	if m.cursor >= rows {
		m.cursor = rows - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.top, _ = m.window(rows)
}

func statusStyle(t theme, s string) lipgloss.Style {
	c := t.accent
	switch {
	case s == "Running" || s == "Available" || s == "Ready":
		c = "#8ce99a"
		if t.stern {
			c = t.text
		}
	case strings.Contains(s, "Crash") || strings.Contains(s, "OOM") || strings.Contains(s, "Err"):
		c = "#ff8787"
		if t.stern {
			c = t.text
		}
	case strings.Contains(s, "Pending") || strings.Contains(s, "BackOff"):
		c = "#ffd43b"
		if t.stern {
			c = t.text
		}
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c))
}

func (m model) View() string {
	t := themes[m.theme]
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(t.accent)).Render("K67")
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted))
	var b strings.Builder

	state := "happy"
	var sel Row
	if len(m.visibleRows()) > 0 {
		state = catState(m.visibleRows(), m.cursor)
		sel = m.visibleRows()[m.cursor]
	}
	plain := "K67  / " + views[m.view] + "   theme: " + t.name + "   " + m.provider.Name()
	header := title + muted.Render(strings.TrimPrefix(plain, "K67"))
	if m.compact() {
		// Short terminal (or Stern): no bubble. The header is the one
		// title line, and outside Stern, Sifu's current one-liner
		// rides along on it, trimmed to what the terminal can show.
		if !t.stern {
			line := sifuSays(state, sel)
			if m.w > 0 {
				room := m.w - len([]rune(plain)) - len([]rune("   · Sifu: ")) - 5 // frame border + padding
				switch {
				case room < 4:
					line = ""
				case len([]rune(line)) > room:
					line = string([]rune(line)[:room-1]) + "…"
				}
			}
			if line != "" {
				header += muted.Render("   · Sifu: " + line)
			}
		}
	} else {
		// Sifu talks: bubble beside the cat, mouth animating on the
		// tick, slash spinning while he thinks in the Ask panel.
		bubble := sifuBubble(state, m.spin, sifuSays(state, sel), m.thinking, t, m.speechN, m.spinnerSet, m.theme)
		header = bubble + "\n" + header + muted.Render("   "+spinnerFrame(m.spinnerSet, m.spin))
	}
	b.WriteString(header + "\n")
	b.WriteString(muted.Render(strings.Repeat("─", 78)) + "\n")

	switch m.mode {
	case "help":
		b.WriteString("Keys: 1-5 views · j/k move · pgup/pgdn page · g/G top/bottom · a Ask K67 · l logs · s scale (deployments)\n")
		b.WriteString("      x delete pod · t theme · v spinner zoo · p pet Sifu · m meow\n")
		b.WriteString("      / filter · ? help · esc back · q quit · (try filtering for a dog)\n")
		b.WriteString("Every change goes through a preview. y confirms, anything else cancels.\n")
		b.WriteString("AI in v0.1 is a local rule engine: no network, no keys, Secrets never leave.\n")
	case "askpreview":
		b.WriteString(lipgloss.NewStyle().Bold(true).Render("Ask K67 — review before sending") + "\n\n")
		b.WriteString("Provider: " + m.llm.Name() + "\n")
		b.WriteString(muted.Render("This is exactly what will be sent. It was redacted locally. Secrets values are never part of it.") + "\n\n")
		for _, l := range strings.Split(m.askPayload, "\n") {
			b.WriteString("  " + l + "\n")
		}
		b.WriteString("\n[enter] send it    [esc] cancel — local playbook only, nothing leaves this machine\n")
	case "logs":
		r := m.visibleRows()[m.cursor]
		b.WriteString("Logs · " + r.Name + "  (redacted locally)\n\n")
		for _, l := range m.logs {
			b.WriteString("  " + l + "\n")
		}
	case "ask":
		r := m.visibleRows()[m.cursor]
		b.WriteString(statusStyle(t, r.Status).Render("● "+r.Status) + "  " + r.Name + "\n\n")
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(t.accent)).Render("✦ "+m.diag.Title) + "\n")
		b.WriteString(wordWrap(m.diag.Likely, 74) + "\n\nNext checks (read-only):\n")
		for _, c := range m.diag.Checks {
			b.WriteString("  · " + c + "\n")
		}
		b.WriteString("\n" + wordWrap(m.diag.Fix, 74) + "\n")
		b.WriteString(muted.Render("\nSources: "+strings.Join(m.diag.Sources, " · ")) + "\n")
		if m.thinking {
			b.WriteString("\n" + spinnerFrame(m.spinnerSet, m.spin) + " Sifu is thinking…\n")
		} else if m.llmErr != "" {
			b.WriteString("\nLLM call failed: " + m.llmErr + "\nThe local playbook above still applies.\n")
		} else if m.llmAnswer != "" && m.llm != nil {
			b.WriteString("\n" + lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(t.accent)).Render("✦ Sifu, via "+m.llm.Name()+":") + "\n")
			b.WriteString(wordWrap(m.llmAnswer, 74) + "\n")
		} else if m.llm != nil {
			b.WriteString(muted.Render("\nLLM: "+m.llm.Name()+" configured — press a again to consult it") + "\n")
		} else {
			b.WriteString(muted.Render("\nEngine: local rules · "+m.llmNote) + "\n")
		}
	case "confirm":
		b.WriteString(lipgloss.NewStyle().Bold(true).Render("Confirm action") + "\n\n")
		b.WriteString("This is exactly what K67 will do. Nothing has happened yet.\n\n")
		b.WriteString("  " + m.confirmText + "\n\n")
		b.WriteString("[y] apply    [any other key] cancel\n")
		if views[m.view] == "deployments" {
			b.WriteString(muted.Render(fmt.Sprintf("\nDiff: replicas %d -> %d · Undo: scale back to %d", m.scaleFrom, m.scaleTo, m.scaleFrom)) + "\n")
		}
	default: // list
		rows := m.visibleRows()
		isPods := views[m.view] == "pods"
		if isPods {
			b.WriteString(fmt.Sprintf("%-30s %-20s %-7s %-18s %-9s %s\n", "NAME", "SIFU CALLS IT", "READY", "STATUS", "RESTARTS", "AGE"))
		} else {
			b.WriteString(fmt.Sprintf("%-34s %-7s %-18s %-9s %-6s %s\n", "NAME", "READY", "STATUS", "RESTARTS", "AGE", "EXTRA"))
		}
		start, end := m.window(len(rows))
		for i := start; i < end; i++ {
			r := rows[i]
			cur := "  "
			line := fmt.Sprintf("%-34s %-7s %-18s %-9d %-6s %s", trunc(r.Name, 34), r.Ready, "● "+r.Status, r.Restarts, r.Age, r.Extra)
			if isPods {
				line = fmt.Sprintf("%-30s %-20s %-7s %-18s %-9d %s", trunc(r.Name, 30), trunc(nickname(r), 20), r.Ready, "● "+r.Status, r.Restarts, r.Age)
			}
			if i == m.cursor {
				cur = "▸ "
				line = lipgloss.NewStyle().Background(lipgloss.Color(t.sel)).Render(line)
			} else {
				line = statusStyle(t, r.Status).Render("") + line
			}
			b.WriteString(cur + line + "\n")
		}
		if len(rows) == 0 {
			b.WriteString(muted.Render("\n  No resources. The cat knocked them off the table. (Or the filter is too narrow.)") + "\n")
		}
		if start > 0 || end < len(rows) {
			b.WriteString(muted.Render(fmt.Sprintf("rows %d-%d of %d · pgup/pgdn scrolls", start+1, end, len(rows))) + "\n")
		}
		if !t.stern && len(rows) > 0 {
			bad := 0
			for _, r := range rows {
				if r.Status != "Running" && r.Status != "Available" && r.Status != "Ready" {
					bad++
				}
			}
			if bad == 0 {
				b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent)).Render(celebration(m.spin)) + "\n")
			}
			b.WriteString(muted.Render(fmt.Sprintf("\n%d %s · %d behaving · %d needing a human", len(rows), views[m.view], len(rows)-bad, bad)) + "\n")
		}
	}

	if m.typing {
		b.WriteString("\n/ filter: " + m.filter + "▌\n")
	}
	if m.toast != "" {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent)).Render("» "+m.toast) + "\n")
	}
	b.WriteString(muted.Render("\n[1-5] views · [a] ask · [l] logs · [s] scale · [x] delete · [t] theme · [v] spinner · [p] pet Sifu · [m] meow · [/] filter · [pgup/pgdn] page · [q] quit"))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(t.border)).
		Padding(1, 2).Render(b.String())
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n-1] + "…"
	}
	return s
}

func wordWrap(s string, w int) string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for _, wd := range words {
		if len(cur)+len(wd)+1 > w {
			lines = append(lines, cur)
			cur = wd
		} else if cur == "" {
			cur = wd
		} else {
			cur += " " + wd
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return strings.Join(lines, "\n")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "pet" {
		n := petSifu()
		fmt.Println(cat("happy", false))
		fmt.Printf("You pet Sifu. He allows it. Purrs: %d\n", n)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "llm-check" {
		cfg := LoadLLMConfig()
		key := "no"
		if cfg.APIKey != "" {
			key = "yes (value not shown)"
		}
		if cfg.Provider == "ollama" {
			key = "not needed (local)"
		}
		fmt.Printf("provider: %s\nmodel:    %s\nbase_url: %s\napi_key:  %s\n", cfg.Provider, cfg.Model, cfg.BaseURL, key)
		if p, note := NewLLM(cfg); p != nil {
			fmt.Println("status:   ready —", p.Name())
		} else {
			fmt.Println("status:   not configured —", note)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "meow" {
		fmt.Println(cat("happy", false))
		fmt.Println("Sifu: Meow. (Translation: the cluster can wait four seconds.)")
		return
	}
	demo := flag.Bool("demo", false, "force the demo cluster")
	ns := flag.String("namespace", "default", "namespace for a real cluster")
	once := flag.String("once", "", "non-interactive: render one view (pods|deployments|services|nodes|events), or 'diagnose <pod-status>'")
	flag.Parse()

	p := pickProvider(*demo, *ns)
	if *once != "" {
		m := initialModel(p)
		if strings.HasPrefix(*once, "diagnose") {
			parts := strings.Fields(*once)
			status := "CrashLoopBackOff"
			if len(parts) > 1 {
				status = parts[1]
			}
			d := Diagnose(Row{Name: "example", Status: status, Restarts: 3}, []string{"password=hunter2 token: abc123"})
			fmt.Printf("%s\n%s\nChecks: %s\nFix: %s\n", d.Title, d.Likely, strings.Join(d.Checks, "; "), d.Fix)
			fmt.Println("Redaction check:", Redact("password=hunter2 and token: abc123"))
			return
		}
		for i, v := range views {
			if v == *once {
				m.view = i
			}
		}
		m.reload()
		fmt.Println(m.View())
		return
	}
	prog := tea.NewProgram(initialModel(p), tea.WithAltScreen())
	if _, err := prog.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "k67:", err)
		os.Exit(1)
	}
}
