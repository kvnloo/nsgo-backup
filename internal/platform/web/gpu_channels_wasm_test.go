//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
)

// TestWebKeepsTheChannelOrder holds WebGPU, when the browser has it, and WebGL 2 to one order of red and blue in every upload, copy and readback (#5325).
func TestWebKeepsTheChannelOrder(t *testing.T) {
	if !js.Global().Get("document").Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	t.Run("webgpu", func(t *testing.T) { gputest.CheckChannelOrder(t, newWebRenderer(t, webgpuHost{})) })
	t.Run("webgl2", func(t *testing.T) { gputest.CheckChannelOrder(t, newWebRenderer(t, webgl2Host{})) })
}

// TestWebCopiesEveryLayer holds WebGPU, when the browser has it, and WebGL 2 to copying every layer, face and slice asked for (#6699).
func TestWebCopiesEveryLayer(t *testing.T) {
	if !js.Global().Get("document").Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	t.Run("webgpu", func(t *testing.T) { gputest.CheckCopies(t, newWebRenderer(t, webgpuHost{})) })
	t.Run("webgl2", func(t *testing.T) { gputest.CheckCopies(t, newWebRenderer(t, webgl2Host{})) })
}
