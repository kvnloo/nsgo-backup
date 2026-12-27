### Fixed

- `nsgo publish -store appstore` reads an app's encryption declarations again; App Store Connect has no such list below an app and answered 404.
- `nsgo publish -store appstore` says before the upload that App Store Connect takes no encryption declaration for third-party cryptography outside the French store, instead of failing with 409 after it.
