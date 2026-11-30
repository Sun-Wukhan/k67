package main

import (
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ---- Fun Pack (v0.3): entertainment lives here ----
// Guardrail from the spec: humour lives in greetings, loading,
// celebrations and Sifu's commentary. Never in error text or
// confirmation prompts. Nothing in this file touches those paths.

// ---- Spinner zoo ----
type spinner struct {
	name   string
	frames []string
}

var spinners = []spinner{
	{"slash", []string{"/", "-", "\\", "|"}},
	{"yarn", []string{"◐", "◓", "◑", "◒"}},
	{"paws", []string{".", "..", "...", "....", "...", ".."}},
	{"fish", []string{"><>", "><> ", "><>  ", "><>   ", "><>  ", "><> "}},
	{"moon", []string{"○", "◔", "◑", "◕", "●", "◕", "◑", "◔"}},
}

func spinnerFrame(set, i int) string {
	s := spinners[((set%len(spinners))+len(spinners))%len(spinners)]
	return s.frames[((i%len(s.frames))+len(s.frames))%len(s.frames)]
}

func spinnerName(set int) string {
	return spinners[((set%len(spinners))+len(spinners))%len(spinners)].name
}

// ---- Typewriter ----
// revealText returns the first n runes of s: Sifu's bubble types
// itself out instead of appearing whole.
func revealText(s string, n int) string {
	r := []rune(s)
	if n >= len(r) {
		return s
	}
	if n < 0 {
		n = 0
	}
	return string(r[:n])
}

// ---- Pod nicknames (cosmetic only; real names are never changed) ----
var nicknamePool = []string{"Captain Whiskers", "Professor Beans", "Little Chaos", "The Nap Manager", "Biscuit", "Sergeant Purr", "Noodle", "The Quiet One"}

func nickname(r Row) string {
	switch {
	case strings.Contains(r.Status, "CrashLoop"):
		return "Sir Tripsalot"
	case strings.Contains(r.Status, "OOM"):
		return "Snack Overflow"
	case r.Status == "Pending":
		return "Still Choosing a Sofa"
	case strings.Contains(r.Status, "ImagePull"):
		return "Waiting For Its Portrait"
	case strings.HasPrefix(r.Name, "web"):
		return "The Greeter"
	case strings.HasPrefix(r.Name, "worker"):
		return "The Busy Paw"
	case strings.HasPrefix(r.Name, "cache"):
		return "The Snack Drawer"
	case strings.HasPrefix(r.Name, "billing"):
		return "The Coin Counter"
	case r.Status == "Running" && r.Restarts >= 3:
		return fmt.Sprintf("Nine Lives, Used %d", r.Restarts)
	}
	h := fnv.New32a()
	h.Write([]byte(r.Name))
	return nicknamePool[int(h.Sum32())%len(nicknamePool)]
}

// ---- Costumes: Sifu wears the theme ----
func costume(themeIdx int) string {
	switch themeIdx {
	case 0:
		return "· tiny apron equipped ·"
	case 1:
		return "· wizard hat equipped ·"
	case 2:
		return "· tiny astronaut helmet ·"
	}
	return ""
}

// ---- Celebrations ----
func allHealthy(rows []Row) bool {
	if len(rows) == 0 {
		return false
	}
	for _, r := range rows {
		if r.Status != "Running" && r.Status != "Available" && r.Status != "Ready" {
			return false
		}
	}
	return true
}

func celebration(frame int) string {
	sparkle := []string{"✦", "·", "*", "✧"}[((frame%4)+4)%4]
	return fmt.Sprintf("%s · ✦ · %s  Sifu does a happy spin: every pod in view is purring  %s · ✦ · %s", sparkle, sparkle, sparkle, sparkle)
}

// ---- Petting Sifu: the purr counter persists ----
var petFileOverride string

func petFile() string {
	if petFileOverride != "" {
		return petFileOverride
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".k67", "purrs")
}

func loadPurrs() int {
	b, err := os.ReadFile(petFile())
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func petSifu() int {
	n := loadPurrs() + 1
	if f := petFile(); f != "" {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = os.WriteFile(f, []byte(strconv.Itoa(n)), 0o644)
	}
	return n
}
