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

**WhatsMySpeed** is a free, open-source, lightweight internet speed monitor and speed test app built for Windows 10 and Windows 11. It displays live upload and download speeds directly on your taskbar beside the system tray.

## ⬇️ Install

- **Microsoft Store (Recommended):** [Download WhatsMySpeed](https://apps.microsoft.com/store/detail/9NJJNDC6VC3Q?cid=DevShareMCLPCS) for automatic updates and clean uninstall.
- **Standalone EXE / ZIP:** Download the latest portable build (`checksums.txt` included) from [GitHub Releases](https://github.com/theshubh77/WhatsMySpeed/releases/latest).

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

- **Live upload and download speeds right on your taskbar:** Updates every second and automatically scales from `B/s` to `GB/s` or `bps` to `Gbps` without jumping around.
- **Built-in internet speed test:** Test Ping, Download, and Upload speeds in one click directly from the dashboard, with automatic Mbps/Gbps scaling and Windows proxy support.
- **Local usage and speed test history:** Track hourly data totals (72 hours), daily totals (90 days), and past speed test results (last 50 runs) on the **Home** tab, with a toggle to pause recording or clear history anytime.
- **Full taskbar customization:** Use the **Customize** tab to switch display modes (`Both`, `Download`, `Upload`, `Hide`), layouts (`Up / Down`, `Down / Up`, `Inline`, `Compact`), label styles (4 arrow styles, `U / D`, `Up / Down`), units (`Bytes/s` or `Bits/s`), installed fonts, weight, italic, size, opacity, frosted pill backdrop, spacing, and separate download/upload colors with a live preview.
- **Flexible taskbar placement:** Use the **Position** tab to dock near the system tray or left side, drag directly along the taskbar, nudge left or right, or lock dragging.
- **Quick right-click menu, tooltips, and smooth UI:** Access modes, arrow styles, layouts, position, units, theme, `Record History`, `Start with Windows`, and `About` directly from the taskbar meter or tray icon, with hover tooltips, confirmation prompts before clearing or resetting, and lightweight animations.
- **Works smoothly on Windows 10 and Windows 11:** Automatically matches Light, Dark, Accent, and High Contrast themes, supports bottom/top/left/right taskbars, avoids other taskbar widgets, and hides during fullscreen apps.
- **Free, open-source, and ad-free with zero tracking:** Keeps settings and history strictly on your PC, with an on-demand **About** tab for support links, rating, changelog, and update checks.

## ⚙️ Settings

All preferences are saved locally in `%APPDATA%\WhatsMySpeed\config.json` (and usage history in `history.json` in the same folder, or inside your app container if installed from the Microsoft Store):

```json
{
  "display_mode": "both",
  "speed_unit": "bytes",
  "label_style": "arrows",
  "layout": "stacked_up",
  "theme": "system",
  "start_with_windows": true,
  "history_enabled": true
}
```

See [PRIVACY.md](PRIVACY.md) for privacy details and [CHANGELOG.md](CHANGELOG.md) for release notes.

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
│   ├── config/             # JSON settings persistence and Windows startup (Run / StartupTask)
│   ├── history/            # Local hourly, daily, and speed test history store (history.json)
│   ├── network/            # Win32 GetIfTable2 monitor and unit formatters
│   ├── speedtest/          # Multi-stream Ping, Download, and Upload speed test engine
│   └── ui/                 # GDI+, overlay, native tooltip, popup menu, tray & dashboard UI
├── CHANGELOG.md            # User-friendly release notes
├── build.ps1               # Build standalone WhatsMySpeed.exe
└── build-msix.ps1          # Stage and package MSIX installer
```

Build an MSIX package:

```powershell
.\build-msix.ps1
```

Override Store identity flags when packaging a release:

```powershell
.\build-msix.ps1 -IdentityName "YourPublisher.WhatsMySpeed" -Publisher "CN=YOUR_PUBLISHER_ID" -PublisherDisplayName "Your Publisher Name" -Version "2.0.0.0"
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
