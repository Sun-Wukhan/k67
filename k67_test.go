package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRedactSecrets(t *testing.T) {
	cases := []string{
		"password=hunter2",
		"api_key: sk-live-123456",
		"Authorization: Bearer abc.def.ghi",
		"token=supersecretvalue",
	}
	for _, c := range cases {
		out := Redact(c)
		for _, leak := range []string{"hunter2", "sk-live-123456", "abc.def.ghi", "supersecretvalue"} {
			if strings.Contains(out, leak) {
				t.Fatalf("redactor leaked %q in %q (input %q)", leak, out, c)
			}
		}
		if !strings.Contains(out, "REDACTED") {
			t.Fatalf("expected REDACTED in %q", out)
		}
	}
}

func TestRedactKeepsNormalText(t *testing.T) {
	in := "INFO job 8841 done in 0.9s"
	if Redact(in) != in {
		t.Fatalf("normal log line was mangled: %q", Redact(in))
	}
}

func TestDiagnosePlaybooks(t *testing.T) {
	for status, want := range map[string]string{
		"CrashLoopBackOff": "crashing",
		"ImagePullBackOff": "not start",
		"Pending":          "pending",
		"OOMKilled":        "killed",
		"Running":          "healthy",
	} {
		d := Diagnose(Row{Status: status}, nil)
		if !strings.Contains(strings.ToLower(d.Title+" "+d.Likely), want) {
			t.Fatalf("status %s: diagnosis %q does not mention %q", status, d.Title+" "+d.Likely, want)
		}
	}
}

func TestDemoProviderHasCatnip(t *testing.T) {
	p := DemoProvider{}
	pods := p.Rows("pods")
	if len(pods) < 5 {
		t.Fatalf("demo cluster too small: %d pods", len(pods))
	}
	found := map[string]bool{}
	for _, r := range pods {
		found[r.Status] = true
	}
	for _, s := range []string{"CrashLoopBackOff", "ImagePullBackOff", "Pending", "OOMKilled"} {
		if !found[s] {
			t.Fatalf("demo cluster is missing a %s pod for the playbooks", s)
		}
	}
}

func TestSifuSpinner(t *testing.T) {
	want := []string{"/", "-", "\\", "|", "/"}
	for i, w := range want {
		if spinFrame(i) != w {
			t.Fatalf("spinFrame(%d) = %q, want %q (the slash must spin / - \\ |)", i, spinFrame(i), w)
		}
	}
}

func TestSifuTalks(t *testing.T) {
	if catFrame("happy", false, 0) == catFrame("happy", false, 1) {
		t.Fatal("Sifu's mouth must move between frames while he talks")
	}
	if !strings.Contains(catFrame("happy", false, 1), "ω") {
		t.Fatal("talking frame should show an open mouth")
	}
	for _, state := range []string{"happy", "happy-ish", "dizzy", "sleepy", "alarmed"} {
		if sifuSays(state, Row{Status: "Running"}) == "" {
			t.Fatalf("Sifu has nothing to say in state %s", state)
		}
	}
	if !strings.Contains(sifuSays("dizzy", Row{Status: "OOMKilled"}), "bowl") {
		t.Fatal("Sifu's OOM line should mention the bowl")
	}
}

func TestFunPackSpinners(t *testing.T) {
	for set := range spinners {
		if spinnerFrame(set, 0) == "" || spinnerName(set) == "" {
			t.Fatalf("spinner set %d is broken", set)
		}
		// frames must cycle back to the start
		if spinnerFrame(set, len(spinners[set].frames)) != spinnerFrame(set, 0) {
			t.Fatalf("spinner set %d does not cycle", set)
		}
	}
}

func TestFunPackTypewriter(t *testing.T) {
	if revealText("hello", 0) != "" || revealText("hello", 2) != "he" || revealText("hello", 99) != "hello" {
		t.Fatal("typewriter reveal is wrong")
	}
	// runes, not bytes: the talking mouth glyph must not split
	if revealText("aωb", 2) != "aω" {
		t.Fatal("typewriter split a multi-byte rune")
	}
}

func TestFunPackNicknames(t *testing.T) {
	if nickname(Row{Status: "CrashLoopBackOff"}) != "Sir Tripsalot" {
		t.Fatal("crash looper must be Sir Tripsalot")
	}
	if nickname(Row{Status: "OOMKilled"}) != "Snack Overflow" {
		t.Fatal("OOM pod must be Snack Overflow")
	}
	r := Row{Name: "mystery-abc", Status: "Running"}
	if nickname(r) == "" || nickname(r) != nickname(r) {
		t.Fatal("pool nicknames must be non-empty and stable")
	}
}

func TestFunPackCelebrationAndPets(t *testing.T) {
	if !allHealthy([]Row{{Status: "Running"}, {Status: "Available"}}) {
		t.Fatal("healthy set not detected")
	}
	if allHealthy([]Row{{Status: "Running"}, {Status: "Pending"}}) {
		t.Fatal("pending pod must break the celebration")
	}
	dir := t.TempDir()
	petFileOverride = dir + "/purrs"
	defer func() { petFileOverride = "" }()
	if petSifu() != 1 || petSifu() != 2 || loadPurrs() != 2 {
		t.Fatal("purr counter must persist and increment")
	}
	if costume(0) == "" || costume(3) != "" {
		t.Fatal("costumes: themes 0-2 wear one, Stern wears none")
	}
}

func TestPageSizeMath(t *testing.T) {
	// Short terminal (an editor panel): compact header, reserve 14.
	if m := (model{h: 18}); m.pageSize() != 4 {
		t.Fatalf("h=18: pageSize = %d, want 4 (compact reserve)", m.pageSize())
	}
	if m := (model{h: 18}); !m.compact() {
		t.Fatal("h=18 must be compact: the speech bubble does not fit")
	}
	// Tall terminal: full bubble header, reserve 19.
	if m := (model{h: 40}); m.pageSize() != 21 {
		t.Fatalf("h=40: pageSize = %d, want 21 (normal reserve)", m.pageSize())
	}
	if m := (model{h: 40}); m.compact() {
		t.Fatal("h=40 with a normal theme must not be compact")
	}
	// The page never shrinks below 1 row, however tiny the terminal.
	if m := (model{h: 12}); m.pageSize() != 1 {
		t.Fatalf("h=12: pageSize = %d, want the minimum 1", m.pageSize())
	}
	// Stern Mode is always compact, whatever the height.
	if m := (model{h: 40, theme: 3}); !m.compact() || m.pageSize() != 26 {
		t.Fatalf("stern h=40: compact=%v pageSize=%d, want true/26", m.compact(), m.pageSize())
	}
	// Unknown height (--once, before the first resize): everything fits.
	if m := (model{}); m.pageSize() < 1000 {
		t.Fatalf("h=0: pageSize = %d, want effectively unlimited", m.pageSize())
	}
}

func manyRows(n int) []Row {
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{Name: fmt.Sprintf("pod-%02d", i), Status: "Running"}
	}
	return rows
}

func TestWindowKeepsCursorVisible(t *testing.T) {
	rows := manyRows(27) // h=18 -> pageSize 8
	// Cursor on the last row: window must end at 27 with cursor inside.
	m := model{h: 18, rows: rows, cursor: 26}
	start, end := m.window(len(rows))
	if end != 27 || m.cursor < start || m.cursor >= end {
		t.Fatalf("cursor 26: window %d-%d does not show it", start, end)
	}
	m.clampTop()
	if m.top != start {
		t.Fatalf("clampTop stored top=%d, window said %d", m.top, start)
	}
	// A stale offset far below the cursor is pulled back up.
	m2 := model{h: 18, rows: rows, cursor: 0, top: 20}
	if s, _ := m2.window(len(rows)); s != 0 {
		t.Fatalf("cursor 0 with top 20: window starts at %d, want 0", s)
	}
	// Fewer rows than a page: everything shows, top clamps to 0.
	m3 := model{h: 18, rows: rows[:4], cursor: 3, top: 9}
	if s, e := m3.window(4); s != 0 || e != 4 {
		t.Fatalf("4 rows: window %d-%d, want 0-4", s, e)
	}
}

func TestPagingKeysKeepCursorVisible(t *testing.T) {
	m := model{h: 18, mode: "list", rows: manyRows(27)}
	for i := 0; i < 12; i++ { // far more pgdns than there are pages
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
		m = nm.(model)
	}
	if m.cursor != 26 {
		t.Fatalf("after pgdns: cursor = %d, want 26 (last row)", m.cursor)
	}
	if start, end := m.window(27); m.cursor < start || m.cursor >= end {
		t.Fatalf("after pgdns: cursor %d outside window %d-%d", m.cursor, start, end)
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = nm.(model)
	if m.cursor != 0 || m.top != 0 {
		t.Fatalf("after g: cursor=%d top=%d, want 0/0", m.cursor, m.top)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	m = nm.(model)
	if m.cursor != 26 {
		t.Fatalf("after G: cursor = %d, want 26", m.cursor)
	}
	if start, end := m.window(27); m.cursor < start || m.cursor >= end {
		t.Fatalf("after G: cursor %d outside window %d-%d", m.cursor, start, end)
	}
}

func TestOnceModeRendersAllRows(t *testing.T) {
	m := model{provider: DemoProvider{}, mode: "list"} // h stays 0, as in --once
	m.reload()
	out := m.View()
	for _, r := range m.visibleRows() {
		if !strings.Contains(out, r.Name) {
			t.Fatalf("--once render is missing row %q", r.Name)
		}
	}
}

func TestCompactHeaderHasNoBubble(t *testing.T) {
	m := model{provider: DemoProvider{}, mode: "list", h: 18, w: 100}
	m.reload()
	out := m.View()
	if strings.Contains(out, "Sifu says:") {
		t.Fatal("compact header must skip the speech bubble")
	}
	if !strings.Contains(out, "· Sifu: ") {
		t.Fatal("compact header should carry Sifu's one-liner on the title line")
	}
	// Stern at any height: title line only, no Sifu line at all.
	m2 := model{provider: DemoProvider{}, mode: "list", h: 40, w: 100, theme: 3}
	m2.reload()
	if out2 := m2.View(); strings.Contains(out2, "Sifu") && strings.Contains(out2, "· Sifu: ") {
		t.Fatal("stern compact header must not append a Sifu line")
	}
}

func TestCatMascot(t *testing.T) {
	c := cat("happy", false)
	if !strings.Contains(c, "/\\_/\\") || !strings.Contains(c, "> ^ <") {
		t.Fatalf("cat mascot malformed: %q", c)
	}
	if cat("happy", true) != "" {
		t.Fatal("stern mode must hide the cat")
	}
	if !strings.Contains(cat("dizzy", false), "@.@") {
		t.Fatal("dizzy cat should have @.@ eyes")
	}
}
