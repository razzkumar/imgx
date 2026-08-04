package imgx

import (
	"math"
	"strconv"
	"strings"
)

// Metadata groups that can carry a print resolution, in the order they are
// trusted. EXIF is the value photo software surfaces as "resolution", JFIF is
// the JPEG APP0 density many editors write instead, and PNG stores a pHYs
// chunk that is conventionally expressed per metre.
const (
	ResolutionSourceEXIF = "EXIF"
	ResolutionSourceJFIF = "JFIF"
	ResolutionSourcePNG  = "PNG"
)

// placeholderDPI is the resolution writers stamp into a freshly created EXIF
// IFD0 when they have no real value. When another group disagrees with it, the
// disagreeing value is the meaningful one.
const placeholderDPI = 72

// resolutionCandidate is one group's view of the image resolution.
type resolutionCandidate struct {
	source string
	x      float64
	y      float64
	unit   string
}

// dpi returns the horizontal resolution normalised to dots per inch.
func (c resolutionCandidate) dpi() float64 {
	res := c.x
	if res <= 0 {
		res = c.y
	}
	return resolutionToDPI(res, c.unit)
}

// parseResolution fills the resolution fields from whichever metadata group
// actually carries them. Reading EXIF alone misses JPEGs whose density lives
// in the JFIF APP0 segment and PNGs that use pHYs, and ignoring the unit makes
// centimetre- and metre-based values look far smaller than they are.
func parseResolution(metadata *ImageMetadata, data map[string]any) {
	candidates := []resolutionCandidate{
		{
			source: ResolutionSourceEXIF,
			x:      resolutionFloat(data, "EXIF:XResolution"),
			y:      resolutionFloat(data, "EXIF:YResolution"),
			unit:   resolutionString(data, "EXIF:ResolutionUnit"),
		},
		{
			source: ResolutionSourceJFIF,
			x:      resolutionFloat(data, "JFIF:XResolution"),
			y:      resolutionFloat(data, "JFIF:YResolution"),
			unit:   resolutionString(data, "JFIF:ResolutionUnit"),
		},
		{
			source: ResolutionSourcePNG,
			x:      resolutionFloat(data, "PNG:PixelsPerUnitX"),
			y:      resolutionFloat(data, "PNG:PixelsPerUnitY"),
			unit:   pngResolutionUnit(data),
		},
	}

	var chosen *resolutionCandidate
	for i := range candidates {
		c := candidates[i]
		if c.x <= 0 && c.y <= 0 {
			continue
		}
		if chosen == nil {
			chosen = &candidates[i]
			continue
		}
		// A placeholder 72 dpi defers to any later group that disagrees; an
		// image really recorded at 72 dpi keeps that value because every group
		// then reports the same number.
		if math.Round(chosen.dpi()) == placeholderDPI && math.Round(c.dpi()) != placeholderDPI {
			chosen = &candidates[i]
			break
		}
	}

	if chosen == nil {
		return
	}

	metadata.XResolution = chosen.x
	metadata.YResolution = chosen.y
	metadata.ResolutionUnit = chosen.unit
	metadata.ResolutionSource = chosen.source
	if dpi := chosen.dpi(); dpi > 0 {
		metadata.DPI = math.Round(dpi)
	}
}

// pngResolutionUnit reports the pHYs unit, which defaults to metres because
// that is the only unit the PNG specification defines for the chunk.
func pngResolutionUnit(data map[string]any) string {
	if unit := resolutionString(data, "PNG:PixelUnits"); unit != "" {
		return unit
	}
	if resolutionFloat(data, "PNG:PixelsPerUnitX") > 0 || resolutionFloat(data, "PNG:PixelsPerUnitY") > 0 {
		return "meters"
	}
	return ""
}

// resolutionToDPI converts a resolution to dots per inch using exiftool's unit
// label. An absent or unrecognised unit is treated as already per inch, which
// is what the overwhelming majority of files mean.
func resolutionToDPI(res float64, unit string) float64 {
	if res <= 0 {
		return 0
	}
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "cm", "centimeters", "centimetres", "per cm":
		return res * 2.54
	case "m", "meters", "metres", "per m":
		return res * 0.0254
	default:
		return res
	}
}

// resolutionFloat reads a numeric tag, tolerating exiftool emitting it as a
// string for some writers.
func resolutionFloat(data map[string]any, key string) float64 {
	if data == nil {
		return 0
	}
	switch v := data[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		return 0
	}
}

func resolutionString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	if v, ok := data[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}
