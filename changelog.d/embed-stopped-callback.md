### Added

- Tell iOS, tvOS and Android hosts once when an embedded app has stopped and its view must be replaced. (#6657 by @houko)

### Fixed

- Let iOS and tvOS hosts release an embedded view in its `onError`, which no longer runs once the view has stopped. (#6657 by @houko)
