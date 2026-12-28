package vkgpu

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
)

type softwareVulkanHost struct{}

func (softwareVulkanHost) NewGPUHeadlessCompute(cfg driver.GPUViewConfig, emit func(*driver.GPUEvent)) (driver.GPUHeadless, error) {
	h, err := newHeadless(cfg, 1, 1, emit, true)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// TestVulkanBarriersInHelpers runs helper functions that wait at barriers on Vulkan, software implementations included (#5453).
func TestVulkanBarriersInHelpers(t *testing.T) {
	prev := driver.GPUHeadlessHost
	driver.GPUHeadlessHost = softwareVulkanHost{}
	r, err := gpu.NewComputeRenderer()
	driver.GPUHeadlessHost = prev
	if err != nil {
		t.Skipf("no Vulkan compute device: %v", err)
	}
	t.Cleanup(r.Close)
	gputest.CheckBarrierHelpers(t, r)
}

// TestVulkanCallEffects calls helpers that write memory within expressions on Vulkan, software implementations included (#6726).
func TestVulkanCallEffects(t *testing.T) {
	prev := driver.GPUHeadlessHost
	driver.GPUHeadlessHost = softwareVulkanHost{}
	r, err := gpu.NewComputeRenderer()
	driver.GPUHeadlessHost = prev
	if err != nil {
		t.Skipf("no Vulkan compute device: %v", err)
	}
	t.Cleanup(r.Close)
	gputest.CheckCallEffects(t, r)
}
