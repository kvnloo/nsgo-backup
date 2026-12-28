### Added

- `nsgotest.EditGPUFeatures` turns single GPU features off in headless tests, such as `ExtendedFormats`. (#5340 by @oneo-me)

### Changed

- Breaking: Limit `NoGPUCompute` to what WebGL 2 and GLES 3.0 share, with `EditGPUFeatures` to turn features on. (#5340 by @oneo-me)

### Fixed

- The software GPU refuses to sample formats and start indirect draws its features rule out. (#5340 by @oneo-me)
