//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linebreaktest"
)

func TestLineBreaks(t *testing.T) {
	linebreaktest.Check(t, new(window), driver.Font{Size: 14, Weight: 400})
}

func TestLineBreaksKeepWords(t *testing.T) {
	// The space a cut line hangs keeps its own box, where DirectWrite by itself gives it the ellipsis's.
	linebreaktest.CheckWords(t, new(window), driver.Font{Size: 14, Weight: 400}, "tabs cut")
}

func TestLineBreaksFillColumns(t *testing.T) {
	// A word breaks after a line's lone hanging tab (#7166).
	linebreaktest.CheckColumns(t, new(window), driver.Font{Size: 14, Weight: 400}, "in the middle")
}
