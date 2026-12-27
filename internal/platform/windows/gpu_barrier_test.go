//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
)

// TestD3D11BarriersInHelpers runs helper functions that wait at barriers through fxc, which refuses a barrier under control flow it finds varying, on WARP (#5453).
func TestD3D11BarriersInHelpers(t *testing.T) {
	prev := driver.GPUHeadlessHost
	driver.GPUHeadlessHost = d3d11Host{d3dDriverWARP}
	defer func() { driver.GPUHeadlessHost = prev }()
	r, err := gpu.NewHardwareRenderer(1, 1, gpu.FormatUndefined)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	gputest.CheckBarrierHelpers(t, r)
}
