### Added

- Add `gpu.NewHardwareRendererFromConfig`, which can run on llvmpipe or WARP for tests without a GPU. (#5360 by @oneo-me)
- Add `gpu.NewComputeRendererFromConfig`, which can run on software Vulkan such as lavapipe. (#5360 by @oneo-me)
- Report in `gpu.AdapterInfo.Software` whether a device draws on the CPU. (#5360 by @oneo-me)
