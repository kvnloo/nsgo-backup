package vt

import "unsafe"

// TrackedRef is a GhosttyTrackedGridRef to the first cell of a row, which it
// follows as the row scrolls, is reflowed or moves into the scrollback. It
// belongs to the screen active when it was made, and does not follow a row
// that inserting or deleting lines moves within the screen.
type TrackedRef uintptr

// TrackRow returns a reference to row y of the active screen and its
// scrollback, 0 when it cannot. Free it, before or after the terminal.
func (t *Terminal) TrackRow(y int) TrackedRef {
	t.scratch.tracked = 0
	if terminalGridRefTrack(t.h, point{tag: pointScreen, y: uint32(max(y, 0))}, &t.scratch.tracked) != 0 {
		return 0
	}
	return TrackedRef(t.scratch.tracked)
}

// TrackedRow returns the row r is at now, among those of its screen and the
// scrollback, and whether the terminal still has it. Its screen must be the
// active one.
func (t *Terminal) TrackedRow(r TrackedRef) (int, bool) {
	if r == 0 {
		return 0, false
	}
	at := &t.scratch.trackedAt
	at.y = 0
	res := call(fnTrackedGridRefPoint, uintptr(r), pointScreen, uintptr(unsafe.Pointer(at)))
	return int(at.y), ok(res)
}

// Free frees the reference.
func (r TrackedRef) Free() {
	if r != 0 {
		call(fnTrackedGridRefFree, uintptr(r))
	}
}
