//go:build js && wasm

package web

import (
	"errors"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

// errNoWebGPU says how to run the tests that need WebGPU, which headless Chromium on Linux leaves off.
var errNoWebGPU = errors.New("no WebGPU device: point NSGO_BROWSER at a script that runs Chromium with --enable-unsafe-webgpu --use-webgpu-adapter=swiftshader")

// webgpuHost makes a WebGPU device on a view of its own, never falling back to WebGL 2.
type webgpuHost struct{}

type webgpuHeadless struct {
	g     *gpuView
	ready *driver.GPUEvent
	reads chan struct{}
	due   int
}

func (h *webgpuHeadless) Ready() *driver.GPUEvent { return h.ready }

func (h *webgpuHeadless) Submit(f driver.GPUFrame) {
	for _, op := range f.Ops {
		if op.Kind == driver.GPUOpReadTexture {
			h.due++
		}
	}
	h.g.submit(f)
}

func (h *webgpuHeadless) Wait() {
	for timeout := time.After(10 * time.Second); h.due > 0; h.due-- {
		select {
		case <-h.reads:
		case <-timeout:
			h.due = 0
			return
		}
	}
}

func (h *webgpuHeadless) Release() {
	h.g.release()
	h.g.v.el.Call("remove")
}

func (webgpuHost) NewGPUHeadless(cfg driver.GPUViewConfig, width, height int, emit func(*driver.GPUEvent)) (driver.GPUHeadless, error) {
	doc := js.Global().Get("document")
	if !doc.Truthy() || !hasNavigatorGPU() {
		return nil, errNoWebGPU
	}
	s := &surface{doc: doc}
	s.env.PixelRatio = 1
	v := s.create(2, driver.KindGPU)
	v.size = driver.Size{Width: driver.Points(width), Height: driver.Points(height)}
	doc.Get("body").Call("appendChild", v.el)
	h := &webgpuHeadless{g: v.gpu, reads: make(chan struct{}, 1024)}
	ready := make(chan *driver.GPUEvent, 1)
	v.gpu.onEvent = func(ev *driver.GPUEvent) {
		if ev.Kind == driver.GPUEventDeviceReady {
			ready <- ev
			return
		}
		emit(ev)
		if ev.Kind == driver.GPUEventReadback {
			h.reads <- struct{}{}
		}
	}
	s.configureGPU(v, cfg)
	s.initPendingGPUs()
	select {
	case h.ready = <-ready:
	case <-time.After(10 * time.Second):
	}
	if h.ready == nil || v.gpu.ctrl.Backend != webgl.BackendWebGPU {
		h.Release()
		return nil, errNoWebGPU
	}
	return h, nil
}

func newWebRenderer(t *testing.T, host driver.GPUHeadlessMaker) *gpu.HardwareRenderer {
	t.Helper()
	defer func(prev any) { driver.GPUHeadlessHost = prev }(driver.GPUHeadlessHost)
	driver.GPUHeadlessHost = host
	r, err := gpu.NewHardwareRenderer(gputest.Width, gputest.Height, gpu.FormatUndefined)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(r.Close)
	return r
}

// TestWebDrawsToOneLevelAndLayer holds WebGPU, when the browser has it, and WebGL 2 to the software device in passes that draw to, resolve into or depth test with textures of several levels, layers and slices (#5323).
func TestWebDrawsToOneLevelAndLayer(t *testing.T) {
	if !js.Global().Get("document").Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	t.Run("webgpu", func(t *testing.T) { gputest.CheckAttachments(t, newWebRenderer(t, webgpuHost{})) })
	t.Run("webgl2", func(t *testing.T) { gputest.CheckAttachments(t, newWebRenderer(t, webgl2Host{})) })
}

// TestWebGPUMakesEachAttachmentViewOnce draws two frames on a device that records its calls, which needs no WebGPU: each attachment has a view of one level and layer, and the second frame makes none (#5323).
func TestWebGPUMakesEachAttachmentViewOnce(t *testing.T) {
	calls := js.Global().Call("eval", `(() => {
		const calls = { views: 0, attachments: [] };
		const pass = { end() {} };
		calls.queue = { submit() {} };
		calls.device = {
			createTexture: () => ({ destroy() {}, createView(desc) { calls.views++; return desc; } }),
			createCommandEncoder: () => ({
				beginRenderPass(desc) {
					for (const c of desc.colorAttachments) {
						calls.attachments.push(c.view);
						if (c.resolveTarget) calls.attachments.push(c.resolveTarget);
					}
					if (desc.depthStencilAttachment) calls.attachments.push(desc.depthStencilAttachment.view);
					return pass;
				},
				finish() {},
			}),
		};
		return calls;
	})()`)
	b := &webgpuBackend{
		g: &gpuView{ctrl: &webgl.Controller{}}, device: calls.Get("device"), queue: calls.Get("queue"),
		textures: map[driver.GPUID]*webgpuTexture{},
	}
	texture := func(id driver.GPUID, desc driver.GPUTextureDesc) driver.GPUResourceOp {
		desc.Width, desc.Height, desc.Usage = 8, 8, driver.GPUTextureRenderAttachment
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateTexture, ID: id, Texture: &desc}
	}
	b.submit(driver.GPUFrame{Ops: []driver.GPUResourceOp{
		texture(1, driver.GPUTextureDesc{Format: driver.GPUFormatRGBA8Unorm, MipLevels: 3}),
		texture(2, driver.GPUTextureDesc{Format: driver.GPUFormatRGBA8Unorm, SampleCount: 4}),
		texture(3, driver.GPUTextureDesc{Format: driver.GPUFormatDepth32Float, Dimension: driver.GPUDim2DArray, Layers: 2}),
	}})
	frame := driver.GPUFrame{Passes: []driver.GPUPass{
		{ColorAttachments: []driver.GPUColorAttachment{{Texture: 1}}, DepthStencil: &driver.GPUDepthStencilAttachment{Texture: 3}},
		{ColorAttachments: []driver.GPUColorAttachment{{Texture: 1, MipLevel: 2}}},
		{ColorAttachments: []driver.GPUColorAttachment{{Texture: 2, ResolveTarget: 1}}},
	}}
	b.submit(frame)
	attachments, views := calls.Get("attachments"), calls.Get("views").Int()
	if attachments.Length() != 5 {
		t.Fatalf("%d attachments, want 5", attachments.Length())
	}
	for i := range attachments.Length() {
		// The multisampled texture has one level and layer, so its default view will do.
		if v := attachments.Index(i); i != 3 && (v.Get("dimension").String() != "2d" || !v.Get("mipLevelCount").Equal(js.ValueOf(1)) || !v.Get("arrayLayerCount").Equal(js.ValueOf(1))) {
			t.Errorf("attachment %d's view: %s", i, js.Global().Get("JSON").Call("stringify", v).String())
		}
	}
	b.submit(frame)
	if n := calls.Get("views").Int(); n != views {
		t.Errorf("the second frame made %d more views", n-views)
	}
}
