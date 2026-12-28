//go:build js && wasm

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestWebGPUSamplesChannelBlocks samples each one- and two-channel compressed format WebGPU and WebGL 2 have here.
func TestWebGPUSamplesChannelBlocks(t *testing.T) {
	prog, err := wgsl.CompilePipeline(testhost.GPUTexelsWGSL)
	if err != nil {
		t.Fatal(err)
	}
	onEachGPUBackend(t, func(t *testing.T, backend webgl.BackendKind) {
		g := newTestGPU(t, backend)
		cases := testhost.SupportedGPUTexels(t.Logf, g.ready.Features, testhost.GPUChannelBlocks())
		t.Logf("%d formats", len(cases))
		g.submit(testhost.GPUTexelsFrame(g.ready.Generation, cases, driver.GPUShaderStage{IR: prog.IR}))
		if err := testhost.CheckGPUTexels(cases, g.readbacks(t, len(cases))); err != nil {
			t.Error(err)
		}
	})
}
