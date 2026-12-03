# Changelog

## 1.0.2 - 2026-12-03

- Settings folder, startup entry and internal names no longer carry the Lumio prefix. Existing settings and the startup entry are copied once on first start (never overwritten, old copy left in place).

## 1.0.1 - 2026-12-01

Colour patch. No new features; key reading, combo, WPM and masking are unchanged.

- Themes are warm now. Neon (violet/cyan) becomes Ember (orange/yellow) and Ice (sky blue) becomes Clay (terracotta/sand). Mono is warm grey instead of blue grey. A saved `neon` or `ice` still loads and maps to Ember or Clay, and `--palette neon` / `--palette ice` keep working.
- The soft halo and the translucent lip under each keycap are gone (flat caps only). A held key lights up and lifts, nothing more. The README no longer calls the keycaps "glowing".
- Dark backdrop is warm charcoal and the light one is cream.
- README images are re-rendered with `go run ./cmd/keyglow --gif`. The GIF palette is now built from each frame's own colours instead of the stock web grid, which added blue dither dots.
- The old "real screenshot" (taken on a Windows runner with the old colours) is removed from the README and the repo. CI still uploads a fresh one as a build artifact; it can be added back after a release is checked on Windows.
- New tests: no theme colour in hue 160-305, legacy theme keys map, GIF palettes have no cold colours.

## 1.0.0 - 2026-11-30

First release.

- Shows the last seven keys and mouse buttons as glowing keycaps. Held keys light up and lift.
- Combo counter that fills while you keep typing, with a flash every 25 keys.
- Live words per minute over the last ten seconds.
- Seven color themes, round or square keys, four sizes, four backgrounds (transparent, dark, green screen, light).
- Clip mode: no tray icon, solid background, for screen recordings.
- Hide mode: letters and digits show as * so a recording never leaks what you typed.
- Drag anywhere to move it. Right-click for the menu. Pause stops reading keys.
- Pure Go, no cgo, no network, no key log. Nothing is written to disk except the settings file.
