// Package assets embeds the application logo and Phosphor icon SVGs directly into the binary.
package assets

import (
	"embed"
)

//go:embed icons/*.svg
var Icons embed.FS

//go:embed app/logo-192.png
var AppLogoPNG []byte

// Icon asset paths within the embedded filesystem.
const (
	IconArrowUpBold         = "icons/arrow-up-bold.svg"
	IconArrowDownBold       = "icons/arrow-down-bold.svg"
	IconCaretUpBold         = "icons/caret-up-bold.svg"
	IconCaretDownBold       = "icons/caret-down-bold.svg"
	IconCaretUpFill         = "icons/caret-up-fill.svg"
	IconCaretDownFill       = "icons/caret-down-fill.svg"
	IconArrowFatUpBold      = "icons/arrow-fat-up-bold.svg"
	IconArrowFatDownBold    = "icons/arrow-fat-down-bold.svg"
	IconArrowFatUpFill      = "icons/arrow-fat-up-fill.svg"
	IconArrowFatDownFill    = "icons/arrow-fat-down-fill.svg"
	IconCaretDoubleUpBold   = "icons/caret-double-up-bold.svg"
	IconCaretDoubleDownBold = "icons/caret-double-down-bold.svg"
	IconArrowCircleUpFill   = "icons/arrow-circle-up-fill.svg"
	IconArrowCircleDownFill = "icons/arrow-circle-down-fill.svg"
	IconGaugeBold           = "icons/gauge-bold.svg"
	IconSunBold             = "icons/sun-bold.svg"
	IconMoonBold            = "icons/moon-bold.svg"
	IconMonitorBold         = "icons/monitor-bold.svg"
	IconGitHubLogoBold      = "icons/github-logo-bold.svg"
	IconHeartBold           = "icons/heart-bold.svg"
	IconHeartFill           = "icons/heart-fill.svg"
)
