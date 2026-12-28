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
	linebreaktest.CheckWords(t, new(window), driver.Font{Size: 14, Weight: 400})
}
