package terminal

import (
	imgcolor "image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// countColor counts the pixels of an opaque color in the tester's last
// frame.
func countColor(t *testing.T, tt *tester, c style.Color) int {
	t.Helper()
	img := tt.Image()
	want := imgcolor.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == want {
				n++
			}
		}
	}
	return n
}

// TestRowDecorationsBackground: the app's background spans paint with
// the rows and follow the scrolling, for no layer of the app's to go
// stale over the grid.
func TestRowDecorationsBackground(t *testing.T) {
	loadLib(t)
	red := style.Hex("#ff0000")
	term, err := New(Options{
		Conn: newPipe(),
		RowDecorations: func(row int) []Decoration {
			if row == 0 {
				return []Decoration{{X0: 0, X1: 9, BG: red}}
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	var b strings.Builder
	for i := range 40 {
		b.WriteString("line " + itoa(i) + "\r\n")
	}
	term.Feed([]byte(b.String()))
	tt := newTester(func() { show(term) }, 400, 200)
	tt.Frame()
	if n := countColor(t, tt, red); n != 0 {
		t.Errorf("row 0's background shows at the bottom of the scrollback: %d pixels", n)
	}
	// To the top of the scrollback, row 0 shows, its span with it.
	for range 20 {
		tt.Wheel(200, 100, 0, -hostNotch())
	}
	tt.Frame()
	if n := countColor(t, tt, red); n == 0 {
		t.Error("row 0's background is missing at the top of the scrollback")
	}
	// Zooming the font keeps the span on its row: the callback runs per
	// absolute row of the scrollback, whatever the grid's geometry.
	term.zoom(Zoom{Steps: 2})
	tt.Frame()
	if n := countColor(t, tt, red); n == 0 {
		t.Error("row 0's background is missing after zooming")
	}
	// Back to the bottom by typing, it goes away again.
	tt.Type("x")
	if n := countColor(t, tt, red); n != 0 {
		t.Errorf("row 0's background shows after typing went to the bottom: %d pixels", n)
	}
}

// TestRowDecorationsForeground: a span's text takes the span's color.
func TestRowDecorationsForeground(t *testing.T) {
	loadLib(t)
	green := style.Hex("#00cc00")
	term, err := New(Options{
		Conn: newPipe(),
		RowDecorations: func(row int) []Decoration {
			if row == 0 {
				return []Decoration{{X0: 0, X1: 3, FG: green}}
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Feed([]byte("colored plain\r\n"))
	tt := newTester(func() { show(term) }, 400, 200)
	tt.SetScale(2)
	tt.Frame()
	if n := countColor(t, tt, green); n == 0 {
		t.Error("the span's text does not take the span's color")
	}
}

// TestRowDecorationsSymbol: a symbol paints in the run's empty cells
// only, a cell with text keeping its own.
func TestRowDecorationsSymbol(t *testing.T) {
	loadLib(t)
	blue := style.Hex("#0000ff")
	term, err := New(Options{
		Conn: newPipe(),
		RowDecorations: func(row int) []Decoration {
			return []Decoration{{X0: 0, X1: 7, Symbol: '|', SymbolColor: blue}}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Feed([]byte("abcdefgh\r\nempty    \r\n\r\n"))
	tt := newTester(func() { show(term) }, 400, 200)
	tt.SetScale(2)
	tt.Frame()
	// Rows of text cover the span's cells: the symbol keeps out of
	// every one of them.
	var lines strings.Builder
	for range 9 {
		lines.WriteString("abcdefgh\r\n")
	}
	term.Feed([]byte("\x1b[2J\x1b[H" + lines.String() + "abcdefgh"))
	tt.Frame()
	if n := countColor(t, tt, blue); n != 0 {
		t.Errorf("the symbol paints over the rows' text: %d pixels", n)
	}
	// An empty screen: every visible cell takes the symbol.
	term.Feed([]byte("\x1b[2J\x1b[H"))
	tt.Frame()
	if n := countColor(t, tt, blue); n == 0 {
		t.Error("the symbol is missing in the empty rows' cells")
	}
}
