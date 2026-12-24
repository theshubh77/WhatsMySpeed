// Package assets embeds the application logo and Phosphor icon SVGs directly into the binary.
package assets

import (
	"embed"
)

//go:embed icons/*.svg
var Icons embed.FS

//go:embed app/logo-192.png
var AppLogoPNG []byte

//go:embed app/logo-mark.png
var AppLogoMarkPNG []byte

//go:embed app/bmc-wordmark.png
var BMCWordmarkPNG []byte

//go:embed app/bmc-button.png
var BMCButtonPNG []byte

// Icon asset paths within the embedded filesystem.
const (
	IconArrowUpBold      = "icons/arrow-up-bold.svg"
	IconArrowDownBold    = "icons/arrow-down-bold.svg"
	IconCaretUpBold      = "icons/caret-up-bold.svg"
	IconCaretDownBold    = "icons/caret-down-bold.svg"
	IconCaretLeftBold    = "icons/caret-left-bold.svg"
	IconCaretRightBold   = "icons/caret-right-bold.svg"
	IconCaretUpFill      = "icons/caret-up-fill.svg"
	IconCaretDownFill    = "icons/caret-down-fill.svg"
	IconArrowFatUpFill   = "icons/arrow-fat-up-fill.svg"
	IconArrowFatDownFill = "icons/arrow-fat-down-fill.svg"
	IconGaugeBold        = "icons/gauge-bold.svg"
	IconSunBold          = "icons/sun-bold.svg"
	IconMoonBold         = "icons/moon-bold.svg"
	IconMonitorBold      = "icons/monitor-bold.svg"
	IconGitHubLogoBold   = "icons/github-logo-bold.svg"
	IconGitHubSponsors   = "icons/github-sponsors.svg"
	IconHeartBold        = "icons/heart-bold.svg"
	IconHeartFill        = "icons/heart-fill.svg"
)
