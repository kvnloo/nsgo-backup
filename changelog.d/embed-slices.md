### Added

- Choose the slices of an embedded iOS or tvOS app with `nsgo build -embed -slices`, such as `device,simulator/arm64`. (#6543)

### Fixed

- Keep the user's `CGO_CFLAGS` and `CGO_LDFLAGS` in iOS and tvOS builds, so an app can link a C library. (#6543)
