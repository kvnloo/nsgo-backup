package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
)

// TestTexturesKeepTheirChannelOrder holds the software device, the host's hardware one and the one that computes, such as Vulkan's, to the same order of red and blue in every upload, copy and readback (#5325).
func TestTexturesKeepTheirChannelOrder(t *testing.T) {
	t.Run("software", func(t *testing.T) {
		r := gpu.NewSoftwareRenderer(1, 1, gpu.FormatUndefined)
		defer r.Close()
		gputest.CheckChannelOrder(t, r)
	})
	t.Run("hardware", func(t *testing.T) {
		r := newHardwareRenderer(t, 1, 1)
		t.Logf("%+v", r.Device().Adapter())
		gputest.CheckChannelOrder(t, r)
	})
	t.Run("compute", func(t *testing.T) {
		r, err := gpu.NewComputeRenderer()
		if err != nil {
			t.Skipf("no hardware GPU that computes: %v", err)
		}
		defer r.Close()
		if r.Device().SupportsRenderPasses() {
			t.Skip("no device for compute alone")
		}
		t.Logf("%+v", r.Device().Adapter())
		gputest.CheckChannelOrder(t, r)
	})
}
