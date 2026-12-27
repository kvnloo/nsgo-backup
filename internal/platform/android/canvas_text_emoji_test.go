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
		// The joiner is an emoji's too, but shapes letters here, so nothing changes for text without emoji.
		{"joiner without emoji", "می\u200d", []string{"می\u200d"}},
		{"joiner before emoji", "ه\u200d" + grin, []string{"outline", "rtl " + grin}},
	}
	var input bytes.Buffer
	binary.Write(&input, binary.BigEndian, uint32(len(cases)))
	for _, tc := range cases {
		var w writer
		writeDrawing(&w, driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillColor(driver.RGB(0)).
			FillText(tc.text, 10, 40, driver.Font{Size: 24, Weight: 400}))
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
