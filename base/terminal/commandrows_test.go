package terminal

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/terminal/internal/vt"
	"github.com/nsgo-dev/nsgo/core"
)

func palette(i uint8) CellColor { return CellColor{Source: PaletteColor, Index: i} }

func TestCommandRows(t *testing.T) {
	span := func(col int, text string, style CellStyle) CommandSpan {
		return CommandSpan{Text: text, Col: col, Cols: len(text), Style: style}
	}
	row := func(spans ...CommandSpan) CommandRow { return CommandRow{Spans: spans} }
	wrapped := func(spans ...CommandSpan) CommandRow { return CommandRow{Spans: spans, Wrapped: true} }
	plain := CellStyle{}
	const a, b, c = "\x1b]133;A\a", "\x1b]133;B\a", "\r\n\x1b]133;C\aout\r\n\x1b]133;D;0\a"
	for _, tc := range []struct {
		name, in string
		want     []CommandRow
	}{
		{"plain", a + "$ " + b + "ls  -l" + c, []CommandRow{row(span(0, "$ ls  -l", plain))}},
		{"colors by source", a + "\x1b[1;32mhi\x1b[0;38;2;1;2;3;48;5;200mrgb\x1b[0m$ " + b + "\x1b[4:3;58;5;9mls\x1b[0m" + c, []CommandRow{row(
			span(0, "hi", CellStyle{Bold: true, Foreground: palette(2)}),
			span(2, "rgb", CellStyle{Foreground: CellColor{Source: RGBColor, RGB: core.RGB(0x010203)}, Background: palette(200)}),
			span(5, "$ ", plain),
			span(7, "ls", CellStyle{Underline: UnderlineCurly, UnderlineColor: palette(9)}),
		)}},
		{"attributes", a + "\x1b[2;3;5;7;8;9;53mx\x1b[0m" + b + c, []CommandRow{row(
			span(0, "x", CellStyle{Faint: true, Italic: true, Blink: true, Inverse: true, Invisible: true, Strikethrough: true, Overline: true}),
		)}},
		{"filled background", a + "\x1b[44mp\x1b[K\x1b[0m\r\n> " + b + "ls" + c, []CommandRow{
			row(span(0, "p"+strings.Repeat(" ", 19), CellStyle{Background: palette(4)})), row(span(0, "> ls", plain)),
		}},
		{"soft wrap", a + "$ " + b + strings.Repeat("a", 20) + c, []CommandRow{
			wrapped(span(0, "$ "+strings.Repeat("a", 18), plain)), row(span(0, "aa", plain)),
		}},
		{"new lines", a + "$ " + b + "a\r\n  b\r\n\r\nc" + c, []CommandRow{
			row(span(0, "$ a", plain)), row(span(0, "  b", plain)), row(), row(span(0, "c", plain)),
		}},
		{"blank first line", a + "\r\n> " + b + "ls" + c, []CommandRow{row(), row(span(0, "> ls", plain))}},
		{"right prompt", a + "$ \x1b7\x1b[16G\x1b]133;P;k=r\aR\x1b8" + b + "ls" + c, []CommandRow{row(span(0, "$ ls", plain), span(15, "R", plain))}},
		{"output on the row", a + "$ " + b + "ls\x1b]133;C\aout\r\n\x1b]133;D;0\a", []CommandRow{row(span(0, "$ ls", plain))}},
		{"wide", a + "漢$" + b + "e\u0301" + c, []CommandRow{row(CommandSpan{Text: "漢$e\u0301", Cols: 4})}},
		{"overwritten", a + "$ " + b + "\x1b]133;C\a\rout\r\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := protocolTerminal(t, Options{})
			term.Resize(20, 8)
			term.Feed([]byte(tc.in))
			marks := term.CommandMarks()
			if len(marks) != 1 {
				t.Fatalf("marks %+v", marks)
			}
			check := func(where string) {
				t.Helper()
				got, ok := term.CommandRows(marks[0].ID)
				if !ok || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("%s: rows %+v, %v, want %+v", where, got, ok, tc.want)
				}
			}
			check("on the screen")
			term.Feed([]byte(strings.Repeat("more\r\n", 50)))
			term.mu.Lock()
			term.term.ScrollToRow(20)
			before := term.term.Scrollbar()
			term.mu.Unlock()
			check("in the scrollback")
			term.mu.Lock()
			defer term.mu.Unlock()
			if after := term.term.Scrollbar(); after != before {
				t.Errorf("the viewport moved from %+v to %+v", before, after)
			}
		})
	}
}

func TestCommandIDLifetime(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(term *Terminal)
		// left are the prompts left, of four, two in the scrollback.
		left string
	}{
		{"scroll", func(x *Terminal) { x.Feed([]byte(strings.Repeat("more\r\n", 100))) }, "1234"},
		{"narrower", func(x *Terminal) { x.Resize(9, 8) }, "1234"},
		{"wider and back", func(x *Terminal) { x.Resize(80, 8); x.Resize(40, 8) }, "1234"},
		{"fewer rows", func(x *Terminal) { x.Resize(40, 3) }, "1234"},
		{"alternate screen", func(x *Terminal) { x.Feed([]byte("\x1b[?1049h")); x.Resize(20, 8); x.Feed([]byte("\x1b[?1049l")) }, "1234"},
		{"redrawn prompt", func(x *Terminal) { x.Feed([]byte("\r\x1b[J" + promptText(4))) }, "1234"},
		{"screen moved to the scrollback", func(x *Terminal) { x.Feed([]byte("\x1b[H\x1b[2J")) }, "1234"},
		{"screen erased", func(x *Terminal) { x.Feed([]byte("\x1b[H\x1b[J")) }, "12"},
		{"scrollback erased", func(x *Terminal) { x.Feed([]byte("\x1b[3J")) }, "34"},
		{"both erased", func(x *Terminal) { x.Feed([]byte("\x1b[H\x1b[2J\x1b[3J")) }, ""},
		{"ClearScreen", func(x *Terminal) { x.ClearScreen() }, "4"},
		{"reset sequence", func(x *Terminal) { x.Feed([]byte("\x1bc")) }, ""},
		{"Reset", (*Terminal).Reset, ""},
		// The third prompt is on row 4 and the fourth on row 7, the last.
		{"a line deleted above", func(x *Terminal) { x.Feed([]byte("\x1b[H\x1b[M")) }, "1234"},
		{"a line inserted and deleted above", func(x *Terminal) { x.Feed([]byte("\x1b[H\x1b[M\x1bM\x1b[2M\x1b[T")) }, "1234"},
		{"a prompt deleted", func(x *Terminal) { x.Feed([]byte("\x1b[5;1H\x1b[3M")) }, "12"},
		{"scrolled down by a prompt", func(x *Terminal) { x.Feed([]byte("\x1b[H\x1b[3L")) }, "12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := protocolTerminal(t, Options{})
			term.Resize(40, 8)
			for n, lines := range []int{4, 4, 2} {
				feedCommand(term, n+1, lines)
			}
			term.Feed([]byte(promptText(4)))
			ids := map[CommandID]string{}
			for i, m := range term.CommandMarks() {
				ids[m.ID] = fmt.Sprint(i + 1)
			}
			tc.do(term)
			var left string
			for _, m := range term.CommandMarks() {
				left += ids[m.ID]
			}
			if left != tc.left {
				t.Errorf("prompts %q are left, want %q", left, tc.left)
			}
			for id, n := range ids {
				rows, ok := term.CommandRows(id)
				if ok != strings.Contains(tc.left, n) || ok && !strings.HasPrefix(rows[0].Spans[0].Text, "p"+n+"$") {
					t.Errorf("rows of prompt %s: %+v, %v", n, rows, ok)
				}
			}
			// A new prompt takes no ID there was.
			term.Feed([]byte("\r\n" + promptText(5)))
			marks := term.CommandMarks()
			if last := marks[len(marks)-1]; ids[last.ID] != "" {
				t.Errorf("a new prompt has the ID of prompt %s", ids[last.ID])
			}
		})
	}
}

// TestCommandIDAfterResizeRedraw resizes as a shell sees it: the prompt is
// cleared for it to draw again.
func TestCommandIDAfterResizeRedraw(t *testing.T) {
	term := protocolTerminal(t, Options{})
	term.Resize(40, 8)
	term.Reset()
	feedCommand(term, 1, 2)
	term.Feed([]byte(promptText(2)))
	before := term.CommandMarks()
	term.Resize(20, 8)
	term.Feed([]byte("\r\x1b[J" + promptText(2)))
	if after := term.CommandMarks(); !slices.Equal(after, before) {
		t.Errorf("marks %+v, want %+v", after, before)
	}
}

func TestCommandIDInCallbacks(t *testing.T) {
	var got []CommandMark
	var term *Terminal
	var drawn []string // the prompt and command as output starts
	term = protocolTerminal(t, Options{OnCommandMark: func(m CommandMark) {
		got = append(got, m)
		if rows, ok := term.CommandRows(m.ID); ok && m.Kind == CommandOutputStart {
			drawn = append(drawn, rows[0].Spans[0].Text)
		}
	}})
	term.Feed([]byte("\x1b]133;C\aout\r\n\x1b]133;D;1\a"))
	feedCommand(term, 1, 1)
	feedCommand(term, 2, 1)
	var ids []CommandID
	for _, m := range got {
		ids = append(ids, m.ID)
	}
	if want := []CommandID{0, 0, 1, 1, 1, 1, 2, 2, 2, 2}; !slices.Equal(ids, want) {
		t.Errorf("IDs %v, want %v", ids, want)
	}
	if want := []string{"p1$ cmd1", "p2$ cmd2"}; !slices.Equal(drawn, want) {
		t.Errorf("rows as output starts: %q, want %q", drawn, want)
	}
	if rows, ok := term.CommandRows(0); ok {
		t.Errorf("rows of no block: %+v", rows)
	}
}

// TestCommandBlocksMatchTheirPrompts runs random sessions and compares every ID
// and row with a plain model: each prompt says its number, and the model reads
// every row of the terminal for them. Each ID must be the one its prompt was
// given, on the prompt's row, and every prompt must have its own.
func TestCommandBlocksMatchTheirPrompts(t *testing.T) {
	seeds := uint64(4)
	if runtime.GOOS == "js" {
		seeds = 2 // the long ones take minutes there
	}
	for seed := range seeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 7))
			var ids []CommandID // of each prompt number
			long := seed%4 >= 2 // thousands of prompts at once, not cleared until late
			scrollback := []int{20_000, 400_000, 50 << 20, 50 << 20}[seed%4]
			shifts := seed%2 == 1 // rows are moved: an ID may end, never move
			term := protocolTerminal(t, Options{Scrollback: scrollback, OnCommandMark: func(m CommandMark) {
				if m.Kind == CommandPromptStart {
					ids = append(ids, m.ID)
				}
			}})
			cols, rows := 40, 12
			term.Resize(cols, rows)
			var log []string
			note := func(format string, args ...any) { log = append(log, fmt.Sprintf(format, args...)) }
			waiting, longest := false, 0
			prompt := func(n int) {
				// A resize leaves the prompt as it is, for no shell draws it again.
				s := fmt.Sprintf("\x1b]133;A;redraw=0\ap%d$ ", n)
				if n%5 == 0 {
					s += "\r\n> "
				}
				term.Feed([]byte(s + "\x1b]133;B\a"))
				waiting = true
			}
			command := func() {
				if !waiting {
					prompt(len(ids))
				}
				term.Feed([]byte(strings.Repeat("c", r.IntN(60)+1) + "\r\n\x1b]133;C\a" + strings.Repeat(strings.Repeat("o", r.IntN(50))+"\r\n", r.IntN(4)) + "\x1b]133;D;0\a"))
				waiting = false
				prompt(len(ids))
			}
			check := func() {
				t.Helper()
				want := map[int]int{} // the row of each prompt there is
				var stray string
				term.mu.Lock()
				_, h := term.term.Size()
				for y := range term.term.ScrollbackRows() + h {
					if p, _ := term.term.ScreenRowInfo(y); p == vt.PromptStart {
						text, _ := term.term.ScreenRowText(y)
						var n int
						if _, err := fmt.Sscanf(string(text), "p%d$", &n); err != nil {
							if shifts {
								continue // output went over a prompt that moved
							}
							stray = fmt.Sprintf("row %d of %d starts a prompt with %q", y, term.term.ScrollbackRows()+h, string(text))
						}
						want[n] = y
					}
				}
				term.mu.Unlock()
				if stray != "" {
					t.Fatalf("%s\n%s", stray, strings.Join(log[max(0, len(log)-12):], "\n"))
				}
				marks := term.CommandMarks()
				number := map[CommandID]int{}
				for n, id := range ids {
					number[id] = n
				}
				for i, m := range marks {
					n, known := number[m.ID]
					if y, there := want[n]; !known || !there || y != m.Row {
						t.Fatalf("mark %d of %d, %+v, is prompt %d's, on row %d (%v)\n%s", i, len(marks), m, n, y, there, strings.Join(log[max(0, len(log)-12):], "\n"))
					}
				}
				longest = max(longest, len(marks))
				if !shifts && len(marks) != len(want) {
					t.Fatalf("%d marks of %d prompts\n%s", len(marks), len(want), strings.Join(log[max(0, len(log)-12):], "\n"))
				}
				if len(marks) == 0 {
					return
				}
				m := marks[r.IntN(len(marks))]
				rows, ok := term.CommandRows(m.ID)
				if prefix := fmt.Sprintf("p%d$", number[m.ID]); !ok || len(rows) == 0 || len(rows[0].Spans) == 0 || !strings.HasPrefix(rows[0].Spans[0].Text, prefix) {
					t.Fatalf("rows of prompt %s: %+v, %v", prefix, rows, ok)
				}
			}
			if long {
				for range refBlocks {
					command()
				}
			}
			const steps = 200
			for step := range steps {
				clears := !long || step > steps*3/4
				switch op := r.IntN(24); op {
				default:
					k := r.IntN(20) + 1
					note("%d commands", k)
					for range k {
						command()
					}
				case 0, 1:
					cols = r.IntN(70) + 10
					note("%d columns", cols)
					term.Resize(cols, rows)
				case 2:
					rows = r.IntN(30) + 2
					note("%d rows", rows)
					term.Resize(cols, rows)
				case 3:
					note("redraw")
					term.mu.Lock()
					_, y := term.term.Cursor()
					y += term.term.ScrollbackRows()
					term.mu.Unlock()
					marks := term.CommandMarks()
					// Fewer rows may leave the cursor below its prompt.
					if n := len(ids) - 1; waiting && n%5 != 0 && len(marks) > 0 && marks[len(marks)-1].Row == y {
						term.Feed([]byte("\r\x1b[J"))
						ids = ids[:n] // it must be given the same ID again
						last := term.marks.lastID
						prompt(n)
						if term.marks.lastID != last && !shifts {
							t.Fatal("a redrawn prompt has a new ID")
						}
					}
				case 4:
					note("erase")
					term.Feed([]byte("\x1b[H\x1b[J"))
					prompt(len(ids))
				case 5:
					note("clear")
					term.Feed([]byte("\x1b[H\x1b[2J"))
					prompt(len(ids))
				case 6:
					if clears && r.IntN(4) == 0 {
						note("erase the scrollback")
						term.Feed([]byte("\x1b[3J"))
					}
				case 7:
					if clears && r.IntN(4) == 0 {
						note("ClearScreen")
						term.ClearScreen()
						waiting = false
						term.Feed([]byte("\r\n"))
					}
				case 8:
					note("alternate screen")
					term.Feed([]byte("\x1b[?1049h" + strings.Repeat("alt\r\n", 40)))
					if r.IntN(2) == 0 {
						cols = r.IntN(70) + 10
						term.Resize(cols, rows)
					}
					term.Feed([]byte("\x1b[?1049l"))
				case 9:
					if clears && r.IntN(4) == 0 {
						note("reset")
						term.Feed([]byte("\x1bc"))
						prompt(len(ids))
					}
				case 10, 11:
					if shifts {
						k := r.IntN(4) + 1
						move := []string{"%dL", "%dM", "%dT"}[r.IntN(3)]
						note("move %d rows with "+move, k, k)
						term.Feed(fmt.Appendf(nil, "\x1b7\x1b[%d;1H\x1b["+move+"\x1b[H\x1bM\x1b8\r\n", r.IntN(rows)+1, k))
						waiting = false
					}
				}
				if step%7 == 0 {
					check()
				}
			}
			check()
			t.Logf("%d prompts, up to %d at once", len(ids), longest)
		})
	}
}
