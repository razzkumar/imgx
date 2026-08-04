package imgx

import "testing"

func TestParseResolution(t *testing.T) {
	tests := []struct {
		name       string
		data       map[string]any
		wantDPI    float64
		wantSource string
		wantUnit   string
	}{
		{
			name:    "no resolution tags",
			data:    map[string]any{"EXIF:Make": "Canon"},
			wantDPI: 0,
		},
		{
			name: "exif resolution in inches",
			data: map[string]any{
				"EXIF:XResolution":    float64(300),
				"EXIF:YResolution":    float64(300),
				"EXIF:ResolutionUnit": "inches",
			},
			wantDPI:    300,
			wantSource: ResolutionSourceEXIF,
			wantUnit:   "inches",
		},
		{
			name: "exif resolution in centimetres is normalised",
			data: map[string]any{
				"EXIF:XResolution":    float64(118),
				"EXIF:ResolutionUnit": "cm",
			},
			wantDPI:    300,
			wantSource: ResolutionSourceEXIF,
			wantUnit:   "cm",
		},
		{
			name: "jfif density used when exif carries none",
			data: map[string]any{
				"JFIF:XResolution":    float64(300),
				"JFIF:ResolutionUnit": "inches",
			},
			wantDPI:    300,
			wantSource: ResolutionSourceJFIF,
			wantUnit:   "inches",
		},
		{
			name: "placeholder exif 72 defers to a disagreeing jfif density",
			data: map[string]any{
				"EXIF:XResolution":    float64(72),
				"EXIF:ResolutionUnit": "inches",
				"JFIF:XResolution":    float64(300),
				"JFIF:ResolutionUnit": "inches",
			},
			wantDPI:    300,
			wantSource: ResolutionSourceJFIF,
			wantUnit:   "inches",
		},
		{
			name: "genuine 72 dpi survives when groups agree",
			data: map[string]any{
				"EXIF:XResolution":    float64(72),
				"EXIF:ResolutionUnit": "inches",
				"JFIF:XResolution":    float64(72),
				"JFIF:ResolutionUnit": "inches",
			},
			wantDPI:    72,
			wantSource: ResolutionSourceEXIF,
			wantUnit:   "inches",
		},
		{
			name: "exif wins when it is not the placeholder",
			data: map[string]any{
				"EXIF:XResolution":    float64(600),
				"EXIF:ResolutionUnit": "inches",
				"JFIF:XResolution":    float64(300),
				"JFIF:ResolutionUnit": "inches",
			},
			wantDPI:    600,
			wantSource: ResolutionSourceEXIF,
			wantUnit:   "inches",
		},
		{
			name: "png pixels per metre are normalised",
			data: map[string]any{
				"PNG:PixelsPerUnitX": float64(11811),
				"PNG:PixelUnits":     "meters",
			},
			wantDPI:    300,
			wantSource: ResolutionSourcePNG,
			wantUnit:   "meters",
		},
		{
			name: "png defaults to metres when the unit tag is absent",
			data: map[string]any{
				"PNG:PixelsPerUnitX": float64(11811),
			},
			wantDPI:    300,
			wantSource: ResolutionSourcePNG,
			wantUnit:   "meters",
		},
		{
			name: "string encoded values are parsed",
			data: map[string]any{
				"EXIF:XResolution":    "300",
				"EXIF:ResolutionUnit": "inches",
			},
			wantDPI:    300,
			wantSource: ResolutionSourceEXIF,
			wantUnit:   "inches",
		},
		{
			name: "falls back to the vertical resolution",
			data: map[string]any{
				"EXIF:YResolution":    float64(150),
				"EXIF:ResolutionUnit": "inches",
			},
			wantDPI:    150,
			wantSource: ResolutionSourceEXIF,
			wantUnit:   "inches",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var metadata ImageMetadata
			parseResolution(&metadata, tt.data)

			if metadata.DPI != tt.wantDPI {
				t.Fatalf("DPI = %v, want %v", metadata.DPI, tt.wantDPI)
			}
			if metadata.ResolutionSource != tt.wantSource {
				t.Fatalf("ResolutionSource = %q, want %q", metadata.ResolutionSource, tt.wantSource)
			}
			if metadata.ResolutionUnit != tt.wantUnit {
				t.Fatalf("ResolutionUnit = %q, want %q", metadata.ResolutionUnit, tt.wantUnit)
			}
		})
	}
}

func TestResolutionToDPI(t *testing.T) {
	tests := []struct {
		res  float64
		unit string
		want float64
	}{
		{300, "inches", 300},
		{300, "", 300},
		{300, "unknown", 300},
		{118, "cm", 299.72},
		{11811, "meters", 300.0},
		{0, "inches", 0},
		{-5, "inches", 0},
	}

	for _, tt := range tests {
		got := resolutionToDPI(tt.res, tt.unit)
		if diff := got - tt.want; diff > 0.01 || diff < -0.01 {
			t.Fatalf("resolutionToDPI(%v, %q) = %v, want %v", tt.res, tt.unit, got, tt.want)
		}
	}
}
