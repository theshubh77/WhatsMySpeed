# Changelog

All notable changes to **WhatsMySpeed** are listed here, written for users of the app.

Install from the [Microsoft Store](https://apps.microsoft.com/store/detail/9NJJNDC6VC3Q?cid=DevShareMCLPCS) or download standalone builds from [GitHub Releases](https://github.com/theshubh77/WhatsMySpeed/releases).

---

## v2.0.0 (Unreleased)

### New Features
- **Windows 10 and Windows 11 support:** Works smoothly on both Windows 10 and Windows 11, including dark mode windows and avoiding the Windows 10 News and interests taskbar button.
- **Usage and Speed History:** Track hourly data usage, daily totals, and saved speed test results right on the **Home** tab. Includes a toggle to pause or resume recording anytime and a button to clear saved history.
- **Full taskbar customization:** A new **Customize** tab lets you pick installed fonts, font weight, italic style, text size, transparency, spacing, frosted pill background, and separate colors for download and upload (applied to icons/labels, values, or both), with a live dark/light background preview.
- **Flexible placement and drag-to-position:** A new **Position** tab lets you place the meter near the system tray or on the left side, drag it directly along the taskbar, nudge it left or right, or lock it in place.
- **About page:** View a short overview, open-source info, support badges (GitHub Sponsors and Buy Me a Coffee), leave a Microsoft Store rating, and check for updates on demand. Microsoft Store installs open Store updates directly.
- **Confirmation prompts:** Actions like clearing history or resetting Customize and Position settings now ask for confirmation first to prevent accidental changes.
- **Helpful tooltips:** Hover over tabs, buttons, toggles, and options to see short explanations.

### Improvements
- **Redesigned dashboard:** Organized into clean **Home**, **Customize**, **Position**, and **About** tabs with consistent sizing, gentler scrolling, and a refreshed transparent app logo across light and dark modes.
- **Multi-gigabit speed tests:** Automatic switching between Mbps and Gbps with a gauge that scales up for faster internet plans.
- **Smarter taskbar spacing:** Better awareness of other taskbar widgets so the speed meter avoids overlapping them.
- **Cleaner arrow spacing:** Reduced extra space between arrows and speed numbers for a tighter, easier-to-read look.

### Fixes
- **More accurate live speeds:** Better filtering of VPN, tunnel, and virtual network connections to avoid double-counting, plus smoother recovery after sleep or network changes.
- **Proxy support for speed tests:** Built-in speed tests now respect your Windows proxy settings.
- **Steadier taskbar position:** Fixed unexpected shifts in placement when restarting or updating taskbar icons.

---

## v1.0.0 (November 27, 2026)

### Initial Release
- **Live taskbar speed meter:** Real-time upload and download speeds displayed right beside the system tray, scaling automatically from `B/s` to `GB/s` (or `bps` to `Gbps`).
- **Built-in speed test:** One-click Ping, Download, and Upload test inside the dashboard with a smooth animated gauge.
- **Flexible display options:** Show `Both`, `Download`, `Upload`, or `Hide`; switch between `Arrows`, `U / D`, or `Up / Down` labels; choose stacked, inline, or compact layouts; and toggle Bytes/s or Bits/s.
- **Light, Dark, and High Contrast themes:** Automatically matches Windows appearance or switches manually in one click.
- **Taskbar orientation and fullscreen awareness:** Supports bottom, top, left, and right taskbars and hides automatically during fullscreen apps.
- **Quick menu and hover tooltip:** Right-click the speed meter or tray icon for quick controls, hover to view live speeds, and optionally start automatically with Windows.
- **Lightweight and private:** Runs quietly in the background with no ads or tracking, keeping settings strictly on your PC. Available on the Microsoft Store and as a standalone portable download.
