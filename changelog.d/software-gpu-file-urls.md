### Fixed

- Load `file:` URLs with a drive letter or a share on `gpu.SoftwareRenderer` on Windows. (#6879 by @oneo-me)
- Stop reading the local file when a `file:` URL for audio, video or a GPU texture names another host. (#6879 by @oneo-me)
