package simplecolor

import (
	"reflect"
	"testing"
)

func TestPaletteToAnsi16(t *testing.T) {
	tests := []struct {
		name  string
		input SimplePalette
		want  SimplePalette
	}{
		{"extended color maps to basic red", SimplePalette{0xD70000}, SimplePalette{0xFF0000}},
		{"different colors collapse to one basic red", SimplePalette{0xD70000, 0xFF0000, 0xFF0000}, SimplePalette{0xFF0000}},
		{"results are sorted", SimplePalette{0xFFFFFF, 0xD70000, 0x000000}, SimplePalette{0x000000, 0xFF0000, 0xFFFFFF}},
		{"nil palette", nil, nil},
		{"empty palette", SimplePalette{}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			original := append(SimplePalette(nil), test.input...)
			got := test.input.ToAnsi16()
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("ToAnsi16() = %v, want %v", got, test.want)
			}
			for index, value := range original {
				if test.input[index] != value {
					t.Fatal("ToAnsi16 modified the input palette")
				}
			}
		})
	}
}
