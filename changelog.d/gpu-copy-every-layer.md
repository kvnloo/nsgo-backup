### Changed

- Breaking: Report GPU copies that do not fit their texture or buffer instead of clipping or skipping them. (#6699 by @oneo-me)
- Breaking: Report GPU copies between textures of different sample counts in favor of ResolveTexture. (#6699 by @oneo-me)

### Fixed

- Copy every layer, cube face and slice a GPU copy asks for on every backend. (#6699 by @oneo-me)
- Copy block-compressed and depth GPU textures on OpenGL, Direct3D 11, WebGL 2 and Android. (#6699 by @oneo-me)
- Copy to GPU textures from buffers that end with the last row on Direct3D 11. (#6699 by @oneo-me)
