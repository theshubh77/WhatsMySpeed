<p align="center">
  <img src="assets/app/logo.svg" alt="WhatsMySpeed Logo" width="88" />
</p>

<h1 align="center">WhatsMySpeed</h1>

<p align="center">
  <a href="https://apps.microsoft.com/store/detail/9NJJNDC6VC3Q?cid=DevShareMCLPCS"><img src="https://img.shields.io/badge/Microsoft_Store-Download-0078D4?logo=microsoft&logoColor=white" alt="Microsoft Store" /></a>
  <a href="https://github.com/theshubh77/WhatsMySpeed/releases/latest"><img src="https://img.shields.io/github/v/release/theshubh77/WhatsMySpeed?color=22D3EE" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.27+" />
  <img src="https://img.shields.io/badge/Platform-Windows%20(x64)-0078D4?logo=windows&logoColor=white" alt="Windows x64" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT" /></a>
</p>

**WhatsMySpeed** is a free, open-source internet speed monitor and speed test app for Windows 10 and Windows 11. It shows your live upload and download speeds right on the taskbar.

## ⬇️ Install

- **Microsoft Store (Recommended):** [Download WhatsMySpeed](https://apps.microsoft.com/store/detail/9NJJNDC6VC3Q?cid=DevShareMCLPCS) for automatic updates and clean uninstall.
- **Standalone EXE / ZIP:** Download the latest portable build from [GitHub Releases](https://github.com/theshubh77/WhatsMySpeed/releases/latest).

## 📸 Screenshots

<table>
  <tr>
    <td align="center">
      <img src="docs/screenshots/1-taskbar-meter.webp" alt="Live Taskbar Speed Meter" width="420" /><br />
      <strong>Live Taskbar Speed Meter</strong>
    </td>
    <td align="center">
      <img src="docs/screenshots/2-controls.webp" alt="Flexible Controls and Layouts" width="420" /><br />
      <strong>Flexible Controls &amp; Layouts</strong>
    </td>
  </tr>
  <tr>
    <td align="center">
      <img src="docs/screenshots/3-speed-test.webp" alt="Built-In Speed Test Gauge" width="420" /><br />
      <strong>Built-In Speed Test</strong>
    </td>
    <td align="center">
      <img src="docs/screenshots/4-themes.webp" alt="Dark and Light Themes" width="420" /><br />
      <strong>Dark &amp; Light Themes</strong>
    </td>
  </tr>
</table>

## ✨ Features

- **Live taskbar speeds:** See download and upload speeds right on your taskbar, in Bytes/s or Bits/s.
- **Pick your network adapter:** Track all active connections automatically or watch just Wi-Fi, Ethernet, or a VPN.
- **Fine-tune how speeds look:** Lock the unit, choose decimal digits, set the refresh rate (`1s` to `5s`), or turn on optional value animations.
- **Quick right-click menu:** Change layout, labels, position, theme, unit, refresh rate, adapter, or visibility from the widget or tray icon.
- **Built-in speed test:** Check Ping, Download, and Upload in one click, with Windows proxy support.
- **Usage & speed history:** View recent hourly usage, daily totals, and past speed tests, or pause and clear history anytime.
- **Customize with live preview:** Adjust layout, arrows or labels, font, size, opacity, spacing, pill style, and colors.
- **Flexible placement:** Place it near the tray or on the left, drag it anywhere, nudge its position, or lock it in place.
- **Made for Windows 10 & 11:** Supports Light, Dark, and High Contrast themes, any taskbar edge, a hover tooltip, and hides in fullscreen apps.
- **Easy startup & updates:** Optionally start silently with Windows, and check for updates right inside the app.
- **Lightweight and private:** Free, open source, no ads, no tracking, and everything stays on your PC.

## 💾 RAM Usage

Approximate memory usage shown in **Task Manager** (actual numbers can vary slightly with Windows version, screen scaling, and saved history):

| Scenario | Approx. RAM |
| :--- | :--- |
| Running in the background (taskbar and tray only) | ~7 to 8 MB |
| App window open (Home, Customize, Position, or About) | ~12 to 15 MB |
| Running a speed test | Temporarily higher (varies with connection speed), then settles back down |
| After closing the app window | Frees window graphics and returns to ~7 to 8 MB |

> Total working set in some monitoring tools can look higher (~30 to 40 MB) because it also counts shared Windows system files that are already loaded in memory.

## ⚙️ Settings

Settings and optional history are saved locally in `%APPDATA%\WhatsMySpeed\` (or inside your app container for the Microsoft Store version).

See [PRIVACY.md](PRIVACY.md) for privacy details and [CHANGELOG.md](CHANGELOG.md) for what changed in each version.

## 🛠️ Build from Source

Requires Windows 10 or Windows 11 (x64) and Go 1.27+ (`CGO_ENABLED=0`).

```powershell
# Build standalone WhatsMySpeed.exe
.\build.ps1
.\WhatsMySpeed.exe

# Run tests and checks
go test -v -count=1 ./...
go vet ./...
```

Use `--tray` to start silently in the taskbar and tray.

<details>
<summary>Project Structure &amp; MSIX Packaging</summary>

```text
WhatsMySpeed/
├── assets/                 # App icon (.ico, .png, .svg) and embedded Phosphor SVGs
├── cmd/whatsmyspeed/       # Entry point, single-instance guard, manifest & Win32 resources
├── docs/screenshots/       # Showcase screenshots for README
├── installer/msix/         # Template MSIX manifest and Store tile assets
├── internal/
│   ├── config/             # Local settings and Start with Windows
│   ├── history/            # Local usage and speed test history
│   ├── network/            # Live speed monitoring and formatting
│   ├── speedtest/          # Built-in speed test engine
│   └── ui/                 # Taskbar overlay, tray menu, and app window
├── CHANGELOG.md            # Release notes
├── build.ps1               # Build standalone WhatsMySpeed.exe
└── build-msix.ps1          # Build MSIX installer
```

Build an MSIX package:

```powershell
.\build-msix.ps1
```

Override Store identity flags when packaging a release:

```powershell
.\build-msix.ps1 -IdentityName "YourPublisher.WhatsMySpeed" -Publisher "CN=YOUR_PUBLISHER_ID" -PublisherDisplayName "Your Publisher Name" -Version "2.2.0.0"
```

</details>

## 🤝 Contributing

Pull requests and bug reports are welcome. Run `go test ./...` and `go vet ./...` before submitting changes.

## 🧑‍💻 Author

Created and maintained by [Shubham Bhamare](https://github.com/theshubh77).

If you find this project useful, consider giving the repository a ⭐!

## 📄 License & Credits

- Licensed under the [MIT License](LICENSE).
- App icon based on `andrsrxn:wifi-in-out` by [Andrés Raxón](https://github.com/andrsrxn/icons) (MIT License).
- UI and direction icons from [Phosphor Icons](https://phosphoricons.com/) (MIT License).
