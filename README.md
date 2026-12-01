<p align="center">
  <img src="assets/demo.gif" alt="Lumio Keys: glowing keycaps for each key pressed, a combo counter and live WPM" width="540">
</p>

<h1 align="center">Lumio Keys</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-keys/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-keys/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/lumio-keys/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-keys?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-keys?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  Show your keystrokes as glowing keycaps, with a combo counter and live WPM.<br>
  For screen recordings, tutorials, coding streams and short vertical clips.<br>
  One small exe. No installer, no account, no network, no key log.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#privacy">Privacy</a>
  &nbsp;|&nbsp;
  <a href="#clip-mode">Clip mode</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---


## Real screenshot

The running window itself, not a mock-up: this is the pixel buffer the app hands to Windows, saved by the CI run on a Windows runner. The window is transparent, so it is shown on a plain dark backdrop.

<p align="center"><img src="assets/real-window.png" alt="Real screenshot of lumio-keys from the Windows CI runner"></p>

## What it does

- **Shows what you press.** The last seven keys and mouse buttons appear as keycaps. A key you hold lights up and lifts, the way a real one sinks.
- **Combo counter.** Keep typing and the streak climbs. The bar fills, and flashes every 25 keys. Stop for a moment and it resets.
- **Live WPM.** Words per minute over the last ten seconds.
- **Looks good in a clip.** Seven color themes, round or square keys, a green-screen background, and sizes from 360 to 960 pixels wide.
- **Light.** Drawn in software, one small window, nothing running in the background but a 60 Hz key check.

<p align="center"><img src="assets/colors.png" alt="All seven color themes" width="640"></p>

## Install

1. Open the [latest release](../../releases/latest) and download `lumio-keys-1.0.0-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `lumio-keys.exe`.
3. The strip appears at the bottom center of your screen. Press some keys.

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash lumio-keys-1.0.0-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Drag anywhere on it | moves it |
| Right-click | Colors, Background, Size, Clip mode, Combo and WPM, Hide letters, Round keys, Pause, Start with Windows, Quit |

Command line: `lumio-keys.exe --palette crimson --clip --bg green` or `--mask` to start with letters hidden.

## Clip mode

For recordings. Turn it on from the menu or start with `--clip`.

- No tray icon, and a solid background (Dark by default, or Green screen to key it out).
- Combo and WPM stay on so the clip has something moving.
- Capture it with whatever you use (OBS window capture, Game Bar, a screen recorder).

## Remove it

No installer is needed, and none is used. Two things can exist outside the folder you unzipped:

- **A startup entry**, only if you turned on **Start with Windows** in the menu. It is a per-user value named `LumioKeys` under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`.
- **Your settings file**, `%AppData%\Lumio\Keys\config.json`.

To remove it cleanly:

1. Right-click it (or its tray icon) and untick **Start with Windows**. This deletes the startup entry. Skip this if the option is not ticked.
2. Right-click and choose **Quit**.
3. Delete `lumio-keys.exe` and the unzipped folder.
4. Optional: delete the `%AppData%\Lumio\Keys` folder. This erases your saved color, size and position. Keep it if you may come back, since the settings are picked up again if you reinstall.

If you delete the exe while Start with Windows is still ticked, the startup entry stays behind and Windows will try to launch a missing file at sign-in. Re-download the exe, tick and untick the option once, then delete it. Or remove the `LumioKeys` value yourself in Task Manager > Startup apps or Registry Editor (the path above).

## Privacy

This is a tool that watches the keyboard, so it should be clear about what it does.

- **It shows keys, it does not keep them.** The last seven keys live in memory for about three seconds and are then dropped. There is no log, no history file and no clipboard access. The only file it writes is `%AppData%\Lumio\Keys\config.json` with your color, size and position. If you tick Start with Windows it also adds a `LumioKeys` startup entry for your user (a registry value, not a file), which unticking removes.
- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **No hooks, no injection.** It does not install a keyboard hook and does not touch other programs. Each frame it asks Windows whether each of about 80 keys is down (`GetAsyncKeyState`, the call games use) and draws the answer.
- **Passwords:** it shows what you type, like any key visualizer. For a recording that must not leak anything, turn on **Hide letters and digits** (letters show as `*`) or **Pause**. Do not leave it running on a shared screen while you type secrets.

## Why another key visualizer?

Keystroke overlays are one of the most asked-for things around desktop toys. People keep opening requests for "show my key presses" and "show how much I typed today" on popular desktop pets, and some report that an app using hooks stops the keys showing at all. The stand-alone tools are usually plain gray boxes, tied to an OBS plugin, or need a runtime. Lumio Keys is one exe, looks good by default, has a combo counter so it feels like a game, and has a hide mode built in.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-keys.git
cd lumio-keys
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o lumio-keys.exe ./cmd/lumio-keys
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/lumio-keys --gif` regenerates the README images on any OS.

## How it works

- `internal/keys/table.go` lists the watched keys: letters, digits, punctuation, modifiers, arrows, F1 to F12 and the three mouse buttons.
- `internal/keys/model.go` holds the strip, the combo, the WPM window and the hide mode. It has no Windows code, which is what the unit tests cover.
- `internal/keys/render.go` is a small anti-aliased software renderer with a built-in 5x7 pixel font. Original art drawn in code, no image assets.
- `internal/overlay` is the Win32 layer: a layered, always-on-top window with per-pixel alpha, and the key check.

## Known limits

- Windows 10 and 11 only.
- It only sees keys on the keyboard layout's standard keys: no media keys, no IME composition text, and letters show as the key, not the character your layout produces.
- Some full-screen games and elevated (administrator) windows do not let a normal program see keys. Run it as administrator if you need those.
- Not code-signed, so SmartScreen warns the first time.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` builds the window and runs 200 frames on fake key presses), not by human eyes on a physical PC. The live key check has only been compiled, never run against a real keyboard. If something feels off, please open an issue with your Windows version.
- It is always on top. Use **Pause** or quit it for full-screen games.

## License

MIT, see [LICENSE](LICENSE). All art is original, drawn in code by this project.

<p align="center">
  Made by <b>Lumio</b>: small, useful and fun things for your desktop.<br>
  <a href="https://payhip.com/lumiodigitalshop">Payhip</a> &middot;
  <a href="https://www.redbubble.com/people/LumioDesignsCo/shop">Redbubble</a> &middot;
  <a href="https://ko-fi.com/lumiostudio">Ko-fi</a>
</p>
