### Changed

- Reuse terminal render state and row buffers in `Mirror.Frame` and avoid per-cell FFI escape allocations. (#6658 by @houko)
