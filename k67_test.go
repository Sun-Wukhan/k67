package main

import (
	"strings"
	"testing"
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
