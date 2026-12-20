// Package network monitors live upload and download bandwidth via Windows IP Helper APIs.
package network

import (
	"fmt"
	"math"
)

// FormattedSpeed splits a formatted rate into numeric value and unit parts
// so UI renderers can align both columns independently without horizontal jitter.
type FormattedSpeed struct {
	Value string
	Unit  string
}

// String returns the single-string representation (e.g. "12.4 MB/s").
func (f FormattedSpeed) String() string {
	return f.Value + " " + f.Unit
}

var (
	byteUnits     = []string{"B/s", "KB/s", "MB/s", "GB/s"}
	bitUnits      = []string{"bps", "Kbps", "Mbps", "Gbps"}
	dataSizeUnits = []string{"B", "KB", "MB", "GB", "TB"}
)

// AutoDecimals preserves dynamic decimal precision based on value magnitude.
const AutoDecimals = -1

// UnitScale controls whether a speed readout auto-scales or stays locked to a fixed tier.
type UnitScale int

const (
	UnitScaleAuto UnitScale = iota
	UnitScaleKilo
	UnitScaleMega
	UnitScaleGiga
)

// FormatOptions customizes unit locking and decimal precision for live speed readouts.
type FormatOptions struct {
	Scale    UnitScale
	Decimals int
}

// FormatSpeed scales bytesPerSec across B/s, KB/s, MB/s, and GB/s (binary 1024 steps).
func FormatSpeed(bytesPerSec float64) FormattedSpeed {
	return formatRate(bytesPerSec, 1024.0, byteUnits)
}

// FormatSpeedWithOptions formats bytesPerSec in bytes/sec units using optional fixed scale and decimals.
func FormatSpeedWithOptions(bytesPerSec float64, opts FormatOptions) FormattedSpeed {
	return formatRateWithOptions(bytesPerSec, 1024.0, byteUnits, opts)
}

// FormatSpeedBits converts bytesPerSec into bits/sec and scales across bps, Kbps, Mbps, and Gbps
// using SI decimal 1000 steps matching ISP plans, speed tests, and Windows Task Manager.
func FormatSpeedBits(bytesPerSec float64) FormattedSpeed {
	return formatRate(bytesPerSec*8.0, 1000.0, bitUnits)
}

// FormatSpeedBitsWithOptions formats bytesPerSec in bits/sec units using optional fixed scale and decimals.
func FormatSpeedBitsWithOptions(bytesPerSec float64, opts FormatOptions) FormattedSpeed {
	return formatRateWithOptions(bytesPerSec*8.0, 1000.0, bitUnits, opts)
}

// FormatBytes formats an accumulated byte count cleanly across B, KB, MB, GB, and TB (binary 1024 steps).
func FormatBytes(totalBytes uint64) FormattedSpeed {
	return formatRate(float64(totalBytes), 1024.0, dataSizeUnits)
}

func formatRate(val, step float64, units []string) FormattedSpeed {
	if math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 || len(units) == 0 {
		unit := "B/s"
		if len(units) > 0 {
			unit = units[0]
		}
		return FormattedSpeed{Value: "0", Unit: unit}
	}

	unitIdx := 0
	for unitIdx < len(units)-1 && val >= step {
		val /= step
		unitIdx++
	}

	// Handle rounding at unit boundaries (e.g., 1023.9 B/s -> 1.00 KB/s or 999.9 bps -> 1.00 Kbps).
	if unitIdx == 0 {
		rounded := math.Round(val)
		if rounded >= step && len(units) > 1 {
			val /= step
			unitIdx++
		} else {
			return FormattedSpeed{
				Value: fmt.Sprintf("%.0f", rounded),
				Unit:  units[0],
			}
		}
	}

	if unitIdx < len(units)-1 && math.Round(val) >= step {
		val /= step
		unitIdx++
	}

	var numStr string
	switch {
	case val < 9.995:
		numStr = fmt.Sprintf("%.2f", val)
	case val < 99.95:
		numStr = fmt.Sprintf("%.1f", val)
	default:
		numStr = fmt.Sprintf("%.0f", val)
	}

	return FormattedSpeed{
		Value: numStr,
		Unit:  units[unitIdx],
	}
}

func formatRateWithOptions(val, step float64, units []string, opts FormatOptions) FormattedSpeed {
	if opts.Scale == UnitScaleAuto && opts.Decimals < 0 {
		return formatRate(val, step, units)
	}
	if len(units) == 0 {
		return FormattedSpeed{Value: "0", Unit: "B/s"}
	}

	dec := opts.Decimals
	if dec >= 0 {
		if dec > 2 {
			dec = 2
		}
	}

	if opts.Scale != UnitScaleAuto {
		unitIdx := 0
		switch opts.Scale {
		case UnitScaleKilo:
			unitIdx = 1
		case UnitScaleMega:
			unitIdx = 2
		case UnitScaleGiga:
			unitIdx = 3
		}
		if unitIdx >= len(units) {
			unitIdx = len(units) - 1
		}
		if math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
			val = 0
		} else {
			val /= math.Pow(step, float64(unitIdx))
		}
		if dec >= 0 {
			return FormattedSpeed{
				Value: formatFixedDecimals(val, dec),
				Unit:  units[unitIdx],
			}
		}
		return FormattedSpeed{
			Value: formatAutoDecimals(val),
			Unit:  units[unitIdx],
		}
	}

	// Auto unit scale with fixed decimal precision.
	if math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return FormattedSpeed{
			Value: formatFixedDecimals(0, dec),
			Unit:  units[0],
		}
	}

	unitIdx := 0
	for unitIdx < len(units)-1 && val >= step {
		val /= step
		unitIdx++
	}
	if unitIdx < len(units)-1 && roundToDecimals(val, dec) >= step {
		val /= step
		unitIdx++
	}
	return FormattedSpeed{
		Value: formatFixedDecimals(val, dec),
		Unit:  units[unitIdx],
	}
}

func formatAutoDecimals(val float64) string {
	switch {
	case val < 9.995:
		return formatFixedDecimals(val, 2)
	case val < 99.95:
		return formatFixedDecimals(val, 1)
	default:
		return formatFixedDecimals(val, 0)
	}
}

func formatFixedDecimals(val float64, dec int) string {
	if math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		val = 0
	}
	rounded := roundToDecimals(val, dec)
	if rounded <= 0 {
		rounded = 0
	}
	return fmt.Sprintf("%.*f", dec, rounded)
}

func roundToDecimals(val float64, dec int) float64 {
	if dec <= 0 {
		return math.Round(val)
	}
	pow := math.Pow(10, float64(dec))
	return math.Round(val*pow) / pow
}
