# Changelog

## [0.8.0] - 2026-12-27

NSGo 0.8.0 unifies semantic theme colors into `core.Color`, adds three-column `SplitView` navigation, rich-editor toolbars and whole-document screen-reader support, compressed/CUDA GPU textures, and pure-Go DMG packaging, and includes breaking API changes listed below.

### Highlights

- **Semantic theme colors.** Widen `core.Color` to `uint64` carrying theme tokens, `currentColor`, and `color-mix()` on `Style` and `Canvas`, with `geometry` value types and `HStack`/`VStack`/`ZStack`. (#5162, #5164, #5190, #5242 by @oneo-me)
- **SplitView and rich-editor UX.** Add three-column `SplitView` (Liquid Glass on iOS), `richeditor` toolbars, `Details`, and block drag handles, and read whole documents to screen readers. (#4813, #5030, #5041, #5250, #5293, #5810, #5812 by @oneo-me)
- **GPU compute, compressed/CUDA textures, and present modes.** Add `gpu.NewComputeRenderer`, BC/BC6H/ETC2/ASTC/KTX2 and `ExternalCUDA` textures, `gpu.Waker`, and mailbox/immediate present. (#2296, #5405, #5487, #5636, #5910, #5918, #6018 by @oneo-me, @houko)
- **Pure-Go DMG, SVG icons, delta patches, and `nsgo serve`.** Build mountless macOS DMGs and `icon.svg` assets in Go, package external builds, serve web builds, and ship binary update patches. (#4936, #5055, #5275, #5319, #5669 by @oneo-me, @Moraxyc)

### Breaking

- Widen `core.Color` to `uint64`, require `Scope.ResolveColor` on tokens, and unify `CurrentColor` and `ParseColor`. (#5162, #5164, #5242 by @oneo-me)
- Remove `DeferredColor`, `DeferredColors`, `DeferredEdgeColors`, `ColorValue`, `ParseColorValue`, and `PaintDeferred`. (#5242 by @oneo-me)
- Remove `Style.Box`, `ui.HStack`, `ui.Spacer`, `ui.Text*`, `ui.Tabular`, `ui.Icon*`, and `ui.Colored`/`Filled`/`Fixed`. (#5162, #5164, #5242 by @oneo-me)
- Drop `*core.Scope` from `ui.FocusRing` and `ui.Hovered`, and make `ui.CardStyle` a `core.Style` value. (#5242 by @oneo-me)
- Pass `core.PressEvent` with held modifier keys to `ui.Link.OnPress`. (#4932)
- Replace `core.View.WheelNotchesOnly` with `core.View.WheelActivation` and return `bool` from `core.View.OnWheel`.
- Show a view's own style during keyframe `Delay` and after the final iteration on every backend by default. (#5377 by @houko)
- Report the active keyboard layout's own letter in `KeyEvent.Key` on Windows and the web too, such as Cyrillic. (#5867 by @oneo-me)
- Count `base.Carousel` slides in tree order when the track runs right to left, matching `Index` and `OnChange`. (#5356 by @oneo-me)
- Replace `AccessibilityDocument.SelectionBounds` with `Runs`, placing text on the `core.Text` showing it. (#4813)
- Take only an expression in `core.Ref.Evaluate`, wrapping statement blocks as `(() => { ... })()`. (#5694 by @houko)
- Editor: Offer Escape to a `richeditor` plugin only when `TakesEscape` is true, and return `Search` as an `Extension`. (#4857, #6196 by @oneo-me, @carvalab)
- Editor: Pass `ScrollAlignment` and `animate` to `richeditor.Ref.RevealPosition`, and a break side to `CoordsAtPos`. (#5639, #5640, #5641 by @oneo-me)
- Editor: Remove `CaptureKeys`, `LastKey`, and `KeyCount` from rich-editor suggestions in favor of `OnKey`. (#5639, #5641 by @oneo-me)
- GPU: Keep `NewHardwareRenderer` for drawing, move Vulkan compute to `NewComputeRenderer`, and own `WriteTexture` bytes. (#4870, #5487 by @oneo-me)
- CLI: Leave non-store macOS packages unsigned without `-sign` or `sign.identity` (pass `-sign -` for ad hoc). (#5669, #5670 by @oneo-me)
- nsgotest: Embed `PointerState` on `Event`, use `[]HeaderSymbol` on `ScreenConfig`, and use `DrawingRenderer`. (#5028, #5385, #5446, #5447 by @oneo-me)
- nsgotest: Remove `App.ScrollHandle` and require `PopupMaterials` explicitly for material popups on macOS. (#5207)

### Added

- Core: Add `NewLinkedSignal`, `Scope.Carry`, `FocusOnTyping`, `WatchBounds`, `WatchDirection`, and `AppDirs`. (#4865, #5182, #5211, #5220, #5356, #5515, #6252, #6476 by @oneo-me, @houko)
- Core: Add stylus `PointerState`, `View.OnAuxClick`, `TouchPassive`, `CancelPress`, and YAML action keymaps. (#5028, #5032, #5144, #5265, #5766 by @oneo-me)
- Core: Add `AccessOpen` confining, `ClipboardOptions.HTML`/`Done`, `SaveOptions` filters, and `Scope.PickMedia`. (#5082, #5168, #5639, #6386, #6387, #6398, #6411 by @oneo-me, @houko, @rxliuli)
- Core: Add `Native.Focusable`, `Input` context-menu actions and reactive `Func` props, and `Ref.CommitComposition`. (#4934, #5072, #5204, #5308, #5309, #5311 by @oneo-me)
- Core: Add `FadingEdge`, `ScrollbarInset`, `FlexContent`, and `List` `RevealIndex`, `OnPrefetch`, and `RetainNearbyRows`. (#5034, #5043, #5403, #5958 by @oneo-me, @houko, @XiaoMengXinX)
- Core: Add `RoleList`, `RoleListItem`, `RoleTabPanel`, `RoleTimer`, `AccessibilityCurrent`, and `ElementsHidden`. (#5113, #5165, #5383, #5408, #6300 by @houko)
- Core: Add `Drawing.SetDither`, `Path.Grow`/`Reset`, `NewDrawing`, `KeyframeAnimation.Fill`, and `LayoutAnimation.OnEnd`. (#5377, #5384, #5405, #5492, #5522, #5733, #6490 by @oneo-me, @houko)
- Styles: Add `@container` queries, `BackgroundClip`, `DecorationZigzag`, `TextIndent`, `ClipPath`, and `FontSmoothing`. (#5044, #5074, #5112, #5140, #5333, #5426 by @oneo-me, @Laotree, @henry-wm)
- Styles: Support theme tokens and `calc()`/`min()`/`max()`/`clamp()` in classes, `cubic-bezier`, and `transition-[...]`. (#5198, #5199, #5201, #5331 by @oneo-me, @QuentinHsu)
- Desktop: Add `desktop.SetAppIcon`, `PanelOptions.Floating`, `WindowLevelScreenSaver`, and Linux primary selection. (#4900, #4984, #5084, #5158)
- Mobile: Add iOS `HoldBackgroundTime`, `OnFileDrop`, `UITextLoupeSession`, `HeaderSymbol.Badge`, and header scroll fade. (#5169, #5446, #5762, #5877, #6296 by @oneo-me, @rxliuli)
- Mobile: Add Android fast-follow asset packs, `allow_backup`, `min_sdk`, `screen_orientation`, and `SharedItem.Subject`. (#5002, #5003, #5106, #5345, #5762 by @oneo-me)
- Media: Add `CanPlayMedia`, `MediaDecoders`, `screencapture.PickStream` audio, Linux MPRIS 2, and web Media Session. (#5527, #5528 by @oneo-me, @Moraxyc)
- Media: Add `audio.MonoOutput`, `PlayerOptions.LoopEnd`, and `Voice` `Offset`, `LoopStart`/`LoopEnd`, and `FadeIn`. (#5222, #5234, #5249, #5374, #5376, #5516, #5913 by @houko, @Laotree)
- Components: Add `MenuButton`, `Sheet` `Detents`/`Grabber`, `AlertConfig.Input`, `Dialog.Busy`, and `NoCloseOnEscape`. (#5005, #5012, #5067, #5069, #5393, #5969, #6032 by @oneo-me, @houko)
- Components: Add `DataTable` cell range selection/copy, `dock.Area.OnPanelDropOutside`, and divider double-click reset. (#4866, #5007, #5008, #5211 by @oneo-me)
- Components: Add `Composer` `ContinueLists`/`SubmitBehavior`/`EditorHeight`, `NumberInput.Live`, and alphanumeric OTP. (#5112, #5996, #6003, #6159, #6268, #6455 by @houko, @Laotree)
- Components: Add `Select` controlled search, `Combobox` `AutoFocus`/`NoFilter`/`Loading`, `OnDraftChange`, and `Row`. (#5067, #5207, #5970, #6144 by @oneo-me, @houko)
- Editor: Add snippet completions, SQL highlighting, `ToggleTabMovesFocus`, and `ReadOnlyFunc`/`SoftWrapFunc`. (#5053, #5213, #5950, #6246, #6270, #6402, #6417 by @houko, @iceyy-y)
- Editor: Add `DiffView` `Decorations`, `NoHighlighting`, `StatsOf`, and `IgnoreWhitespace`, and `TextView.Headings`. (#5209, #5400, #5401, #6309, #6471 by @oneo-me, @houko)
- RichEditor: Auto-grow up to `MaxHeight`, track scrolling, preserve link titles, and add regex escapes and `$&`/`$$`. (#4857, #5638, #5640 by @oneo-me, @carvalab)
- Terminal: Add Sixel and iTerm2 inline images, bundled themes, `MouseReportingBypass`, `SelectedText`, and TUI cells. (#4985, #5171, #5219, #5415, #6262, #6320 by @oneo-me)
- GPU: Add 3D and mip/layer storage textures, `@builtin(frag_depth)`, float/`RG11B10Float`, and `CheckPipelineLowering`. (#5097, #5317, #5339, #6023, #6027, #6050 by @houko)
- GPU: Add handle `Closed`/`OnClose` hooks, `SurfaceSampleCount`, `ViewDimension` checks, and indirect/step-rate flags. (#5259, #5334, #5461, #5908, #6258, #6259 by @houko)
- WebView: Add `AllowNavigation`, `OnDownloadStart`, `OnFullScreenChange`, `Inspectable`, and `RunInBackground`. (#5108, #5351, #5518, #5696, #5701, #5703, #6460 by @oneo-me, @houko)
- i18n: Add pure-Go CLDR `NewCollator`, `FormatUnit`, `FormatRelativeTime`, `FormatList`, and `FormatNumberWith` options. (#5193, #5194 by @oneo-me)
- Services: Add experimental Linux BlueZ (`ble`), Linux Secret portal, `gamepad.WithBackButtons`, and widget animations. (#5154, #5381, #5394, #5964 by @operaodev, @v-elves, @houko)
- Targets: Add HarmonyOS stylus/accent/transition/`ClipPath`, web `onPanic`/`onExit` and `web.mount`, and `build.cgo`. (#5079, #5087, #5132, #5193, #5221, #5316 by @oneo-me, @houko)
- CLI & Testing: Add `nsgo check -format json` and Tailwind checks, `-embed -slices`, and `LayoutTree`/`ViewPacing`. (#5165, #5433, #5903, #5915, #6110, #6462, #6543 by @houko, @iFwu)

### Changed

- Core: Cut view commit, text cache, Tailwind class merge, frame-move, and layout stats overhead, and add phase traces. (#5520, #5521, #6476 by @oneo-me)
- Core: Preserve native views and focused inputs across `Dynamic` reruns, append `storage.log`, and narrow `List` culling. (#4888, #4917, #4960, #5182, #5185, #5343, #5403 by @oneo-me, @XiaoMengXinX)
- Core: Keep renamed or moved public APIs for one minor release as deprecated `//go:fix inline` forwarders. (#4899)
- Components: Eliminate quadratic passes in large `RichEditor`, `Editor`, `TextView`, `Combobox`, `DiffView`, and `Plot`. (#5230, #5503, #5504 by @oneo-me)
- Media & Canvas: Support 12032×9024 bitmaps, zero-alloc `FillRect`/`StrokeRect`, shared rasters, and Java decodes. (#4883, #4896, #5047, #5825, #6006 by @oneo-me, @Moraxyc, @houko, @Laotree)
- Rendering: Unify border-over-child stacking, 8-space `Text` tabs, `SelectionColor` tinting, and stack transitions. (#5141, #5178, #5892, #5893, #5896, #6311 by @oneo-me)
- Apple: Keep iOS navigation bars fixed across pushes, morph iOS 26 Liquid Glass `MenuButton`s, and decode in sRGB/P3. (#4872, #5069, #5617, #5769, #5972 by @oneo-me)
- Android: Widen `TEXT_BATCH` stack packing, cut blur/frame/bitmap allocations, and use native system scroll indicators. (#4910, #4961, #4962, #5035, #5522, #6476 by @oneo-me, @XiaoMengXinX)
- Linux & Windows: Cut view memory ~45%, widen Linux text batches, nine-slice D2D shadows, and draw Win11 materials. (#4871, #4873, #5207, #5444, #5501, #6013, #6476 by @oneo-me)
- CLI: Narrow cross-target `nsgo check`, emit one-line `nsgo i18n` catalogs, and parallelize `nsgo test -target web`. (#5105, #5160, #5304, #5669, #6264 by @oneo-me, @OpenWaygate)

### Fixed

- Core: Fix `List` anchor/reorder drift, nested mounts, lazy `Each` reveal reflows, and spare-cell animation suspension. (#4881, #4958, #5468, #5469, #5483, #5956, #6111, #6221 by @oneo-me, @houko, @XiaoMengXinX, @rxliuli, @Laotree, @iFwu)
- Core: Fix responder bubbling, double-click modal dismissal, `Dynamic` hover/holder handoff, Tab order, and `OnError`. (#5387, #5836, #6108, #6359, #6376, #6486, #6492, #6530 by @oneo-me, @houko, @XiaoMengXinX, @J4ck1e2000, @iFwu)
- Layout & Styles: Fix intrinsic flex `MinWidth`, wrapping `MaxContent`, `AspectRatio` clamping, and `Fixed` insets. (#4941, #5201, #5391, #5392, #5957, #6031, #6335, #6405 by @oneo-me, @houko, @J4ck1e2000, @iceyy-y, @kvnloo, @751836594)
- Layout & Styles: Eliminate arm64 fused multiply-add color, gradient, raster, and keyframe drift relative to amd64. (#5297, #5914, #6021, #6079, #6163 by @houko)
- Accessibility & Input: Fix modal screen-reader isolation, non-Latin shortcuts, Tab stops, Escape, and read-only Return. (#5115, #5204, #5358, #5774, #5867, #5868, #5869, #5871, #6196, #6202, #6357, #6362 by @oneo-me, @houko)
- Components: Fix `DataTable` RTL, cell Tab stops, and column sizing, `DatePicker` presets, and `DockArea` compact drags. (#5211, #5341, #5398, #5862, #5998, #6010, #6160, #6244 by @oneo-me, @houko, @Laotree, @J4ck1e2000)
- Components: Fix `Slider`/`Carousel` RTL, popup focus restoration, disabled field fading, and `Dialog` tall scrolling. (#5207, #5356, #5626, #5627, #5761, #5771, #5881, #5949, #5958, #6011, #6064, #6242, #6243, #6361 by @oneo-me, @houko, @J4ck1e2000, @everyx)
- Editor: Fix CJK carets, 20k-line horizontal scrolling, `ReplaceAll` >10k matches, echo races, and iOS touch selection. (#5227, #5348, #5400, #5951, #6160, #6246, #6275, #6280, #6329 by @oneo-me, @houko, @rxliuli)
- RichEditor: Fix Select All commands, IME composition undo/replacement, RTL tables, bubble menus, and Markdown saves. (#4890, #5217, #5362, #5363, #5365, #5638, #5639, #5640, #5810, #5820, #6107, #6118 by @oneo-me, @J4ck1e2000, @iFwu, @751836594)
- TextView & Terminal: Fix CJK autolinks, padded-span selections, table floors, Sixel/Kitty seams, and TUI layout. (#4945, #4985, #5171, #5215, #5225, #5230, #5248, #5415, #6358, #6421 by @oneo-me, @houko, @everyx, @Diffumist)
- GPU: Prune non-fragment WGSL helpers, and fix WGSL handle helpers, built-in stages, AMD `insertBits`, and `select`. (#4891, #5335, #5532, #5629, #5650, #5651, #5912, #6049, #6053, #6066, #6151, #6476 by @oneo-me, @houko, @J4ck1e2000, @751836594)
- GPU: Fix D3D11 graphics storage, Metal discrete buffers, GL OOMs and upright textures, and software taps. (#5247, #5324, #5338, #5339, #5419, #5488, #5489, #5624, #5675, #5708, #5722, #6156 by @oneo-me, @houko, @Laotree)
- GPU: Fix frame fences, handle races, image texture conversions, draw index bases, and WebGL buffer copies. (#5986, #6015, #6017, #6020, #6045, #6214, #6258, #6260, #6292 by @houko, @J4ck1e2000)
- Media: Trim MP3 delays, fix WebP colors and VP8X sizes, and share frozen canvas pixel buffers. (#4875, #4926, #4939, #5024, #5110, #5276, #5647, #5906, #6042, #6059, #6147, #6148, #6314, #6348 by @oneo-me, @houko, @J4ck1e2000, @abdelrahmanwesamgad, @AtharvVhanalkar, @751836594)
- WebView: Support CSP-strict `Evaluate`, dialog/file prompts, pointer lock, hidden reloads, and Android `WebHTML` bridge. (#5694, #5695, #5697, #5698, #5699, #6476, #6477 by @oneo-me, @houko)
- Apple: Fix autorelease pools, CJK selection/breaks, synthetic italics, gradients, and full-screen hide. (#4980, #4999, #5264, #5272, #5332, #5364, #5389, #5423, #5471, #5486, #5498, #5531, #5622, #5646, #5891, #5894, #5905, #6456 by @oneo-me, @houko, @J4ck1e2000, @iFwu, @Laotree)
- Apple: Fix macOS 27 titlebars/trays/privacy, sub-image renders, input baselines, file drags, and trackpad swipes. (#5336, #5648, #5769, #5952, #5976, #6070, #6094, #6353, #6455, #6475 by @oneo-me, @houko, @J4ck1e2000, @rxliuli, @ayangweb, @abdelrahmanwesamgad, @monkeyWie)
- Apple: Fix iOS 26 header glass, expanded `SplitView` hangs, view filters, first-use `gpu.View`/haptics, and sheets. (#5301, #5446, #5688, #5972, #6106, #6130, #6133, #6154, #6155, #6287, #6390 by @oneo-me, @houko, @rxliuli)
- Android: Fix scroll/clip gates, pull-to-refresh, zoom/snap settling, and touchpad wheel/pinch. (#4878, #4885, #4909, #4946, #4947, #4956, #4957, #4983, #5102, #5245, #5671, #5884, #6124, #6198, #6199, #6339, #6347, #6450 by @oneo-me, @houko, @XiaoMengXinX, @J4ck1e2000, @XYenon)
- Android: Fix input selection/undo, modal keyboard focus, CJK text retries, picked-image OOMs, and 3D transitions. (#5021, #5457, #5482, #5672, #5762, #5778, #5859, #5896, #6025, #6026, #6311 by @oneo-me, @houko, @XiaoMengXinX)
- Linux: Fix Wayland activation and backdrop blur, GTK 4.14 glyph widths, Pango CJK baselines, and BlueZ cancel. (#764, #4913, #4929, #4994, #5229, #5310, #5451, #5490, #5491, #5584, #5718, #5850, #5990, #6029, #6067, #6470 by @oneo-me, @houko, @everyx, @operaodev)
- Linux: Fix IBus composition, input paste/focus events, popup placement, window sizing, alerts, and tray restarts. (#5772, #5773, #5848, #5849, #5853, #5857, #5861, #5863, #5865, #5866, #5872, #5875, #5878, #6013, #6037, #6363, #6385 by @oneo-me, @houko)
- Windows: Fix IME `FocusOnTyping`, ARM64 emoji/UIA, input scaling/drops, clipboard, and dark resize. (#4862, #4907, #4995, #5063, #5509, #5618, #5734, #5782, #5858, #5870, #5873, #5874, #5876, #6197, #6316, #6317, #6369, #6476 by @oneo-me, @houko, @Moraxyc, @iceyy-y, @NemoAlex)
- Windows: Fix nine-sliced D2D swap-chain retries, tray menus, MSIX/path validation, and busy-file reinstalls/uninstalls. (#5240, #5412, #5444, #6022, #6080, #6164 by @oneo-me, @houko, @ayangweb)
- Web: Fix Chromium image freeing, touch/scroll/hit-slop/IME handling, and tinted image caching. (#5223, #5273, #5372, #5388, #5439, #5764, #5765, #5766, #5767, #5880, #5882, #6182, #6298, #6334, #6337, #6422 by @oneo-me, @houko)
- Web: Fix modal stacking and entrance cancellation, accessible groups, and keyframe continuity. (#5407, #5768, #5854, #5855, #5856 by @oneo-me, @houko)
- HarmonyOS & MiniProgram: Fix ArkUI hit-testing, sticky headers, and scroll zoom, and mini-program/game touches. (#5883, #5898, #5899, #5900, #5901 by @oneo-me)
- Updater & CLI: Fix cross-process update locks, in-place macOS bundle swaps, icon fallback without Xcode, and CI runners. (#4856, #4940, #5118, #5189, #5367, #5463, #5704, #5961, #5993, #5994, #6019, #6454 by @oneo-me, @houko, @Laotree, @carvalab, @henry-wm, @751836594)
- nsgotest: Isolate target file/URL actions, fix simulator logs and header presses, and align headless focus waits. (#4959, #4979, #5165, #5379, #5380, #5382, #5608, #5692, #5916, #5919, #5947, #5968, #5974, #5991, #5995, #6038, #6047, #6063 by @houko, @J4ck1e2000)
- nsgotest: Fix macOS popup screenshots, iOS/Android scroll steps, posted dialog presses, and offscreen audio/idle tests. (#6073, #6077, #6129, #6132, #6140, #6174, #6222, #6223, #6253, #6282, #6295, #6364, #6374, #6457 by @oneo-me, @houko)

### Security

- Re-verify mirror update manifests against the origin and adopt newer origin builds to prevent stale mirror pinning. (#4901 by @houko)
- Scope update manifest replay protection to the installation's own channels so other channels cannot mask replays. (#4901 by @houko)
- Reject update manifests naming a different application ID and emit the app ID from `nsgo build` and `nsgo sign updates`. (#4901 by @houko)
- Cap update downloads strictly at the signed byte length and fail sources that truncate payloads early. (#4901 by @houko)
- Restrict the macOS update helper to requests from the parent app and re-verify staged bundles before swapping. (#4901 by @houko)

### Migrating from 0.7

- `core.Color`: now `uint64` carrying semantic tokens, `CurrentColor`, and `ParseColor("color-mix(...)")`; remove `DeferredColors`, `ColorValue`, `ParseColorValue`, and `PaintDeferred`, and call `cx.ResolveColor(c)` before `.Components()` or `.Dark()`.
- `ui` stacks, text, icons, and fills: replace `Style.Box` / `ui.HStack` / `ui.Spacer` with `core.VStack` / `core.HStack` / `core.Spacer`, `ui.Text*` with `core.Text` (`core.Format`), `ui.Icon*` with `core.Icon`, and `ui.Colored`/`Filled` with `core.Color*`/`ui.Color*`.
- `ui` style helpers: `ui.FocusRing(cx)` → `ui.FocusRing()`, `ui.Hovered(cx, c)` → `ui.Hovered(c)`, `ui.CardStyle(cx)` → `ui.CardStyle`.
- `ui.Link.OnPress`: `func()` → `func(core.PressEvent)`.
- `core.View` wheel handling: `WheelNotchesOnly: true` → `WheelActivation: core.WheelActivation{Source: core.WheelNotches}`; `OnWheel: func(e core.WheelEvent)` → `OnWheel: func(e core.WheelEvent) bool`.
- `core.KeyframeAnimation`: set `Fill: core.AnimationFillForwards` (or `Both`) to retain the final keyframe after completion.
- `core.Ref.Evaluate`: pass a single JS expression; wrap multi-statement scripts in `(() => { ... })()`.
- `core.AccessibilityDocument`: replace `SelectionBounds` with `Runs` (`[]core.AccessibilityRun`) on the rendered `core.Text`.
- `base/richeditor`: set `Plugin.TakesEscape`, add `richeditor.Search(...)` to `Extensions`, update `RevealPosition(pos, align, animate)` and `CoordsAtPos(pos, side)`, and replace suggestion `CaptureKeys`/`LastKey`/`KeyCount` with `OnKey`.
- `gpu`: use `gpu.NewComputeRenderer` for headless Vulkan compute/ray queries, and pass an unaliased slice to `Device.WriteTexture` (which takes ownership without copying).
- `nsgo build` on macOS: pass `-sign -` explicitly for ad-hoc signing when no signing identity is configured.
- `nsgotest`: read `ev.Pointer` from `PointerState`, use `[]HeaderSymbol` on `RightSymbols`, use `nsgotest.DrawingRenderer` instead of `RenderDrawing`, drop `ScrollHandle`, and set `Env{PopupMaterials: true}` for material popups.

```diff
// Unified semantic and deferred colors on core.Style
- mix, err := core.ParseColorValue("color-mix(in srgb, currentColor 50%, white)")
- s := core.Style{
-     DeferredColors: &core.DeferredColors{Background: core.CurrentColor},
-     Shadows:        []core.BoxShadow{{Spread: 2, DeferredColor: mix}},
- }
+ mix, err := core.ParseColor("color-mix(in srgb, currentColor 50%, white)")
+ s := core.Style{
+     Background: core.CurrentColor,
+     Shadows:    []core.BoxShadow{{Spread: 2, Color: mix}},
+ }
```

```diff
// Core stacks, text formatting, and wheel consumption
- ui.HStack("gap-2", ui.Textf("Count: %d", n), ui.Spacer())
+ core.HStack("gap-2", core.Text{ContentFunc: core.Format("Count: %d", n)}, core.Spacer{})

- core.View{WheelNotchesOnly: true, OnWheel: func(e core.WheelEvent) { handle(e) }}
+ core.View{
+     WheelActivation: core.WheelActivation{Source: core.WheelNotches},
+     OnWheel:         func(e core.WheelEvent) bool { return handle(e) },
+ }
```
