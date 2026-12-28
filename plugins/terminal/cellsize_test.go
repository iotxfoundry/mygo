package terminal

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCellSizeProbe(t *testing.T) {
	term, _ := New(Options{Command: []string{"sh", "-c", "printf 'X\\r\\n'"},
		Font: Font{Family: "RobotoMono Nerd Font", Size: 11}})
	term.Resize(100, 30)
	tt := ui.NewTester(func() { View(term).Style(style.Width(1458), style.Height(700)) }, 1458, 700)
	for range 5 {
		tt.Frame()
	}
	t.Logf("cellW=%v cellH=%v cols=%v rows=%v", float32(term.v.cellW)/term.v.scale, float32(term.v.cellH)/term.v.scale, term.v.cols, term.v.rows)
}
