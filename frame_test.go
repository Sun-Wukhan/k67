package main

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// Regression guard: the rendered frame must fit the terminal height,
func TestFrameFitsHeight(t *testing.T) {
	for _, h := range []int{16, 18, 20, 24, 30, 40} {
		m := initialModel(DemoProvider{})
		m.h, m.w = h, 100
		m.rows = manyRows(27)
		got := lipgloss.Height(m.View())
		if got > h {
			t.Errorf("h=%d: frame is %d lines (overflow %d)", h, got, got-h)
		} else {
			t.Logf("h=%d: frame %d lines, ok", h, got)
		}
		m.cursor = 26
		m.clampTop()
		got = lipgloss.Height(m.View())
		if got > h {
			t.Errorf("h=%d cursor=26: frame is %d lines (overflow %d)", h, got, got-h)
		}
	}
}
