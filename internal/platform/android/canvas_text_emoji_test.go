package android

import (
	"bytes"
	"encoding/binary"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestCanvasTextEmojiRunsOnJVM checks what CanvasNode draws of
// geometric-precision text: its letters as one outline, and only whole
// emoji sequences as glyphs, left to right, sheared (#6649).
func TestCanvasTextEmojiRunsOnJVM(t *testing.T) {
	testhost.RequireSource(t)
	const thumb, grin = "👍🏽", "😀"
	cases := []struct {
		name, text string
		want       []string
	}{
		{"letters", "Go", []string{"outline"}},
		{"digits", "Go 123 #*", []string{"outline"}},
		{"skin tone", "Go " + thumb, []string{"outline", thumb}},
		{"emoji first", grin + " Go", []string{"outline", grin}},
		{"emoji between", "Go" + grin + "Go" + thumb + "!", []string{"outline", grin, thumb}},
		{"neighbors stay together", "Go " + grin + thumb, []string{"outline", grin + thumb}},
		{"joined", "Go 👩🏽‍💻.", []string{"outline", "👩🏽‍💻"}},
		{"flags", "Go 🇯🇵🏴󠁧󠁢󠁥󠁮󠁧󠁿", []string{"outline", "🇯🇵🏴󠁧󠁢󠁥󠁮󠁧󠁿"}},
		{"keycaps", "12\ufe0f\u20e33#\u20e3", []string{"outline", "2\ufe0f\u20e3", "#\u20e3"}},
		{"text selector", "Go ❤\ufe0e!", []string{"outline", "❤\ufe0e"}},
		{"right to left", "אב " + grin + " גד " + thumb, []string{"outline", "rtl " + thumb, "rtl " + grin}},
		{"both directions", "Go " + grin + " אב " + thumb + " גד", []string{"outline", grin, "rtl " + thumb}},
		// Joiners and selectors shape letters here (#6691).
		{"Persian joiner", "می\u200d", []string{"outline"}},
		{"Persian non-joiner", "می\u200cخواهم", []string{"outline"}},
		{"Hindi joiner", "क्\u200dष", []string{"outline"}},
		{"Hindi non-joiner", "क्\u200cष", []string{"outline"}},
		{"selectors after letters", "a\ufe0f ا\ufe0e 1\ufe0e", []string{"outline"}},
		{"Persian joiner and emoji", "ه\u200d می\u200cخواهم " + grin, []string{"outline", "rtl " + grin}},
		{"Hindi joiner and emoji", "क्\u200dष " + thumb + " क्\u200dष", []string{"outline", thumb}},
		{"family", "क्\u200dष 👨\u200d👩\u200d👧", []string{"outline", "👨\u200d👩\u200d👧"}},
		{"emoji selector", "क्\u200dष ❤\ufe0f 5\ufe0f\u20e3", []string{"outline", "❤\ufe0f", "5\ufe0f\u20e3"}},
		// Only the color font has a keycap, whatever comes before it.
		{"letter keycap", "a\u20e3 b", []string{"outline", "\u20e3"}},
		{"joiner before emoji", "ه\u200d" + grin, []string{"outline", "rtl " + grin}},
	}
	var input bytes.Buffer
	binary.Write(&input, binary.BigEndian, uint32(len(cases)))
	for _, tc := range cases {
		var w writer
		writeDrawing(&w, driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillColor(driver.RGB(0)).
			FillText(tc.text, 10, 40, driver.Font{Size: 24, Weight: 400}), true)
		n := binary.BigEndian.Uint32(w.buf[:4])
		input.Write(w.buf[:4+n])
	}
	java, classes := compileCanvasText(t)
	cmd := exec.CommandContext(t.Context(), java, "-Djava.awt.headless=true", "-cp", classes, "dev.oneo.nsgo.CanvasTextEmojiCheck")
	cmd.Stdin = &input
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("CanvasTextEmojiCheck: %v\n%s", err, &stderr)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != len(cases) {
		t.Fatalf("CanvasTextEmojiCheck printed %d lines, want %d:\n%s", len(lines), len(cases), out)
	}
	for i, tc := range cases {
		if got := strings.Split(lines[i], "|"); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q drew %q, want %q", tc.name, tc.text, got, tc.want)
		}
	}
}
