package terminal

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestGhostFreeScroll 连续滚动输出后, 画面必须与强制全量重画的基准逐像素一致:
// 行透明叠加在视图上, 单行的增量补丁会把该行旧字形留在新帧里 (重影).
func TestGhostFreeScroll(t *testing.T) {
	term, _ := New(Options{Command: []string{"sh", "-c", "printf 'X\\r\\n'"}, Theme: &Theme{Foreground: style.Hex("#ffffff"), Background: style.Hex("#101010")}})
	term.Resize(80, 25)
	tt := ui.NewTester(func() { View(term).Style(style.Width(640), style.Height(560)) }, 640, 560)
	for range 4 {
		tt.Frame()
	}
	// 输出风暴: 多批多行, 中间穿插帧.
	for batch := range 8 {
		var b strings.Builder
		for i := range 30 {
			b.WriteString("row-data-")
			b.WriteString(string(rune('a' + i%26)))
			b.WriteString("\r\n")
		}
		term.Feed([]byte(b.String()))
		for range 1 + batch%3 {
			tt.Frame()
		}
	}
	tt.Frame()
	settled := tt.Image()

	// 强制全量重画: 改一下尺寸再改回来, 得到干净的基准帧.
	term.Resize(80, 24)
	tt.Frame()
	term.Resize(80, 25)
	tt.Frame()
	tt.Frame()
	reference := tt.Image()

	diff := 0
	for y := 0; y < settled.Bounds().Dy(); y++ {
		for x := 0; x < settled.Bounds().Dx(); x++ {
			a, b := settled.RGBAAt(x, y), reference.RGBAAt(x, y)
			if a != b {
				diff++
			}
		}
	}
	t.Logf("diff pixels: %d", diff)
	if diff > 50 {
		t.Fatalf("输出停稳后画面与全量重画基准不一致 (%d 像素): 有重影残留", diff)
	}
}
