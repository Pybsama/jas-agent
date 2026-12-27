package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/jasonli0226/jas-agent/internal/assert"
)

func TestScrollbackUsesTerminalPalette(t *testing.T) {
	c := newTestChat(t, newTestBackend(t))
	block := toolRow("shell", map[string]any{"command": "echo hi"}, "ok", "hi", 40)
	for _, tc := range []struct {
		name string
		env  []string
		want string
	}{
		{"no color", []string{"TERM=xterm-256color", "COLORTERM=truecolor", "NO_COLOR=1"}, ""},
		{"indexed", []string{"TERM=xterm-256color"}, "48;5;"},
		{"true color", []string{"TERM=xterm-256color", "COLORTERM=truecolor"}, bgSeq(toolOkBg)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.update(tea.ColorProfileMsg{Profile: colorprofile.Env(tc.env)})
			c.run(c.m.print(block))
			screen := c.m.Screen()
			got := screen[len(screen)-1]
			assert.Eq(t, ansi.Strip(got), ansi.Strip(block))
			if tc.want == "" {
				assert.NotContains(t, got, "48;")
				assert.NotContains(t, got, "38;")
			} else {
				assert.Contains(t, got, tc.want)
			}
			printed := c.m.Printed()
			assert.Eq(t, printed[len(printed)-1], block)
		})
	}
}
