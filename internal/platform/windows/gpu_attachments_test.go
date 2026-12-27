//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
)

// warpHost makes a Direct3D 11 device on WARP, which every Windows machine has.
type warpHost struct{}

func (warpHost) NewGPUHeadless(cfg driver.GPUViewConfig, width, height int, emit func(*driver.GPUEvent)) (driver.GPUHeadless, error) {
	d3d, err := createD3D(d3dDriverWARP)
	if err != nil {
		return nil, err
	}
	h, err := mountGPUDevice(d3d, cfg, width, height, emit)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// TestD3D11DrawsToOneLevelAndLayer holds Direct3D 11 to the software device in passes that draw to, resolve into or depth test with textures of several levels, layers and slices (#5323).
func TestD3D11DrawsToOneLevelAndLayer(t *testing.T) {
	prev := driver.GPUHeadlessHost
	driver.GPUHeadlessHost = warpHost{}
	defer func() { driver.GPUHeadlessHost = prev }()
	r, err := gpu.NewHardwareRenderer(gputest.Width, gputest.Height, gpu.FormatUndefined)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	gputest.CheckAttachments(t, r)
}
