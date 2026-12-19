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

**WhatsMySpeed** is a free, open-source, lightweight internet speed monitor and speed test app built for Windows. It displays live upload and download speeds directly on your taskbar beside the system tray.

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
- **Built-in internet speed test:** Test Ping, Download, and Upload speeds in one click directly from the dashboard, with no browser tabs needed.
- **Customize labels, display modes, and taskbar layouts:**
  - **Show:** `Both`, `Download`, `Upload`, or `Hide`
  - **Labels:** `Arrows`, `U / D`, or `Up / Down`
  - **Layouts:** `Stacked (Upload Top)`, `Stacked (Download Top)`, `Inline`, or `Compact`
  - **Units:** `Bytes/s (MB/s)` or `Bits/s (Mbps)`
  - **Quick access:** Right-click the taskbar meter or tray icon anytime, or hover to view live speeds.
- **Matches Windows Light and Dark themes automatically:** Also supports manual Light/Dark switching and High Contrast mode.
- **Free, open-source, and ad-free with zero tracking:** Uses around 5-6 MB of RAM in the background, supports `Start with Windows`, hides during fullscreen apps, and stores settings only on your PC.

## ⚙️ Settings

All preferences are saved locally in `%APPDATA%\WhatsMySpeed\config.json` (or inside your app container if installed from the Microsoft Store):

```json
{
  "display_mode": "both",
  "speed_unit": "bytes",
  "label_style": "arrows",
  "layout": "stacked_up",
  "theme": "system",
  "start_with_windows": true
}
```

See [PRIVACY.md](PRIVACY.md) for privacy details and [CHANGELOG.md](CHANGELOG.md) for release notes.

## 🛠️ Build from Source

Requires Windows (x64) and Go 1.27+ (`CGO_ENABLED=0`).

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
│   ├── network/            # Win32 GetIfTable2 monitor and unit formatters
│   ├── speedtest/          # Multi-stream Ping, Download, and Upload speed test engine
│   └── ui/                 # GDI+, overlay, native tooltip, popup menu, tray & dashboard UI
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
