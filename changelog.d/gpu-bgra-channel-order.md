### Added

- Use `FormatBGRA8UnormSRGB` textures on WebGL 2. (#5325 by @oneo-me)

### Fixed

- Read `FormatBGRA8UnormSRGB` textures back with red and blue in place on Direct3D 11. (#5325 by @oneo-me)
- Copy buffers to BGRA textures with red and blue in place on OpenGL and WebGL 2. (#5325 by @oneo-me)
- Upload BGRA textures with red and blue in place on WebGL 2. (#5325 by @oneo-me)
- Reorder the pixels `WriteTextureRGBA` and `WriteCubeFaceRGBA` upload to BGRA textures. (#5325 by @oneo-me)
