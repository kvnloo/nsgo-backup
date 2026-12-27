//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAccessibilityCurrentBatchGating(t *testing.T) {
	defLegacy := defaultsWithCurrent(true, true, true, true, true, true, true, true, true, true, false)
	defCapable := defaultsWithCurrent(true, true, true, true, true, true, true, true, true, true, true)
	if len(defCapable) != len(defLegacy)+1 || defCapable[len(defCapable)-1] != byte(driver.AccessibilityCurrentNone) {
		t.Fatalf("defaultsWithCurrent lengths = (%d, %d), trailing = %d", len(defLegacy), len(defCapable), defCapable[len(defCapable)-1])
	}

	vp := driver.ViewProps{Role: driver.RoleLink, Label: "Page 2", Current: driver.AccessibilityCurrentPage}
	batch := &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemViewProps, ID: 1, ViewProps: &vp}},
	}
	var oldB, newB writer
	encodeBatchWithCurrent(&oldB, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, false, nil, "", nil, nil, nil, nil)
	encodeBatchWithCurrent(&newB, batch, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, nil, "", nil, nil, nil, nil)
	// First batch adds 1 byte in defaultProps + 1 byte in ItemViewProps = 2 bytes.
	if len(newB.buf) != len(oldB.buf)+2 {
		t.Fatalf("batch with capAccessibilityCurrent len = %d, want legacy (%d) + 2", len(newB.buf), len(oldB.buf))
	}
}
