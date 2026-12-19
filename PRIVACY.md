# Privacy Policy - WhatsMySpeed

Last updated: December 19, 2026

**WhatsMySpeed** is an open-source, privacy-first Windows network speed monitor.

## 1. Local Speed Monitoring
- Live upload and download counters on the taskbar are read strictly locally from the Windows IP Helper API (`GetIfTable2`).
- **No traffic contents, URLs, DNS queries, browsing history, or packet payloads are ever inspected, recorded, or transmitted.**

## 2. Optional Built-In Speed Test
- Only when you explicitly click **Run Speed Test** (or **Test Again**), WhatsMySpeed performs HTTPS latency, download, and upload throughput tests against **Cloudflare Edge** (`https://speed.cloudflare.com/__down` and `/__up`).
- Your IP address is seen solely by Cloudflare Edge endpoints as part of handling those standard HTTPS test requests. No account, device identifier, or user data is sent or retained by the developer.

## 3. Optional On-Demand Update Check
- Only on the **standalone EXE** build, and only when you explicitly click **Check Now** on the **About** tab, WhatsMySpeed sends a single HTTPS request to the GitHub Releases API (`https://api.github.com/repos/theshubh77/WhatsMySpeed/releases/latest`) to compare version numbers.
- No update checks run in the background. When installed from the **Microsoft Store**, WhatsMySpeed never contacts GitHub and instead opens the Microsoft Store updates page.

## 4. Local Settings and Usage History
- All preferences (display, layout, font, spacing, color, position, theme, startup, and history toggle) are stored strictly locally on your device inside `%APPDATA%\WhatsMySpeed\config.json` (or inside your Windows app package container when installed from the Microsoft Store).
- When history recording is enabled, aggregate hourly totals (last 72 hours), daily totals (last 90 days), and saved speed test results (last 50 runs) are stored strictly locally in `history.json` alongside `config.json`. You can pause recording or clear all saved history at any time from the app or right-click menu.
- Startup registration uses either the standard Windows `StartupTask` API (Microsoft Store version) or `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` (standalone version) and can be disabled at any time in the app, the tray menu, or Windows Settings -> Apps -> Startup.

## 5. Telemetry, Ads & Third-Party Sharing
- **WhatsMySpeed** contains **no analytics, no telemetry, no crash reporters, no advertisements, and no third-party tracking SDKs**.
- **No personal data is collected, sold, or shared.**

## 6. Contact
- Author: **Shubham Bhamare** ([LinkedIn](https://www.linkedin.com/in/theshubh77))
- Source & Issue Tracker: [github.com/theshubh77/WhatsMySpeed](https://github.com/theshubh77/WhatsMySpeed)
