package simplecolor

import (
	"math"
	"testing"
)

func FuzzOKLCHRoundTrip(f *testing.F) {
	// Cover the RGB cube, including its faces and edges, without relying on
	// random fuzzing to discover saturated or boundary colors.
	const gridStep = 17
	for red := 0; red <= 255; red += gridStep {
		for green := 0; green <= 255; green += gridStep {
			for blue := 0; blue <= 255; blue += gridStep {
				f.Add(uint8(red), uint8(green), uint8(blue))
			}
		}
	}
	// Exercise every neutral shade and the sRGB transfer-function boundary
	// (between channel values 10 and 11), with each channel independently.
	for channel := 0; channel <= 255; channel++ {
		value := uint8(channel)
		f.Add(value, value, value)
		f.Add(value, uint8(10), uint8(11))
		f.Add(uint8(11), value, uint8(10))
		f.Add(uint8(10), uint8(11), value)
	}

	f.Fuzz(func(t *testing.T, red, green, blue uint8) {
		original := FromRGBA(uint32(red), uint32(green), uint32(blue), 255)
		converted := original.ToOKLCH()
		// Matrix approximations can put white just outside the nominal bounds.
		const epsilon = 1e-7
		if math.IsNaN(converted.L) || math.IsInf(converted.L, 0) ||
			converted.L < -epsilon || converted.L > 1+epsilon {
			t.Fatalf("%s: invalid lightness %g", original.ToHex(), converted.L)
		}
		if math.IsNaN(converted.C) || math.IsInf(converted.C, 0) || converted.C < 0 {
			t.Fatalf("%s: invalid chroma %g", original.ToHex(), converted.C)
		}
		if math.IsNaN(converted.H) || math.IsInf(converted.H, 0) || converted.H < 0 || converted.H >= 360 {
			t.Fatalf("%s: invalid hue %g", original.ToHex(), converted.H)
		}

		restored := FromOKLCH(converted.L, converted.C, converted.H)
		gotRed, gotGreen, gotBlue := restored.RGB8()
		// Quantization may change a channel by one 8-bit step, but should
		// never cause larger drift, even near black or on the gamut boundary.
		if abs(int(red)-int(gotRed)) > 1 || abs(int(green)-int(gotGreen)) > 1 || abs(int(blue)-int(gotBlue)) > 1 {
			t.Fatalf("%s -> %+v -> %s: round-trip drift exceeds one channel step", original.ToHex(), converted, restored.ToHex())
		}
	})
}
