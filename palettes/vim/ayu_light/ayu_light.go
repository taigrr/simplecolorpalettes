// Package ayu_light contains the color palette from the ayu_light vim-airline theme.
package ayu_light

import (
	"sort"
	"sync"

	"github.com/taigrr/simplecolorpalettes/simplecolor"
)

var (
	once   sync.Once
	colors = simplecolor.SimplePalette{
		0x55b4d4,
		0x6c7680,
		0x86b300,
		0xf51818,
		0xfa8d3e,
		0xfafafa,
	}
)

func GetPalette() (sp simplecolor.SimplePalette) {
	once.Do(func() {
		sort.Sort(colors)
	})
	return colors
}
