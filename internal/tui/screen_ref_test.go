package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// screenRef is screen as it was before the footer was built once per frame.
func screenRef(m Model) string {
	m.foot = nil
	var body []string
	switch {
	case m.view == viewDetail:
		body = m.detailView()
	default:
		switch m.view {
		case viewList:
			body = m.listView()
		case viewHistory:
			body = m.historyView()
		case viewRun:
			body = m.runView()
		case viewConns:
			body = m.connsView()
		case viewWizard:
			if m.wiz != nil {
				body = m.wiz.view(m.width, m.bodyHeight())
			}
		}
		body = window(body, m.offset[m.view], m.bodyHeight(), m.view != viewRun && m.view != viewWizard)
	}
	if len(body) > m.bodyHeight() {
		body = body[:m.bodyHeight()]
	}
	for len(body) < m.bodyHeight() {
		body = append(body, "")
	}
	for i, l := range body {
		body[i] = ansi.Truncate(l, m.width, "…")
	}
	return m.ui.modals.View(strings.Join(append(append(m.header(), body...), m.footer()...), "\n"), m.width)
}

// bytesDiffer counts the positions where a and b differ, and the length difference.
func bytesDiffer(a, b string) int {
	n := max(len(a), len(b)) - min(len(a), len(b))
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}

func TestScreenMatchesReference(t *testing.T) {
	base := func() Model { return loaded(t, testHome(t)) }
	keys := func(m Model, ks ...string) Model {
		for _, k := range ks {
			switch k {
			case "enter":
				m = sendAll(t, m, keyEnter)
			case "esc":
				m = sendAll(t, m, keyEsc)
			case "down":
				m = sendAll(t, m, keyDown)
			default:
				m = sendAll(t, m, keyRunes(k))
			}
		}
		return m
	}
	status := base()
	status.status, status.statusAt = statusMsg{Text: "alpha: done"}, time.Now()
	states := []struct {
		name string
		m    Model
	}{
		{"list", base()},
		{"list filter", keys(base(), "/", "a", "l")},
		{"list ask", keys(base(), "d")},
		{"list status", status},
		{"detail", keys(base(), "enter")},
		{"detail second row", keys(base(), "enter", "down")},
		{"detail off", keys(base(), "down", "enter")},
		{"detail broken file", keys(base(), "down", "down", "enter")},
		{"history", keys(base(), "H")},
		{"stream history", keys(base(), "enter", "H")},
		{"dry run", keys(base(), "t")},
		{"conns", keys(base(), "c")},
		{"conns tested", keys(base(), "c", "down", "t")},
		{"conn form", keys(base(), "c", "n")},
		{"conn explorer", keys(base(), "c", "enter")},
		{"replication form", keys(base(), "n")},
		{"stream form", keys(base(), "enter", "E")},
		{"source preview", keys(base(), "enter", "p")},
		{"keys screen", keys(base(), "?")},
		{"commands", sendAll(t, base(), keyCtrlP)},
	}
	sizes := [][2]int{{200, 60}, {100, 24}, {80, 24}, {60, 12}, {40, 8}, {20, 5}, {1, 1}}
	frames, worst := 0, 0
	for _, s := range states {
		for _, size := range sizes {
			mm, _ := s.m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m := mm.(Model)
			m.screen() // a wizard's view takes the size
			want, got := screenRef(m), m.screen()
			frames++
			if d := bytesDiffer(want, got); d > 0 {
				worst = max(worst, d)
				t.Errorf("%s at %dx%d: %d bytes differ\nwant:\n%s\ngot:\n%s", s.name, size[0], size[1], d, ansi.Strip(want), ansi.Strip(got))
			}
		}
	}
	t.Logf("%d frames, worst difference %d bytes", frames, worst)
}
