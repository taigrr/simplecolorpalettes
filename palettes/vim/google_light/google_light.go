// Package google_light contains the color palette from the google_light vim-airline theme.
package google_light

import (
	"sort"
	"sync"

	"github.com/taigrr/simplecolorpalettes/simplecolor"
)

var (
	once   sync.Once
	colors = simplecolor.SimplePalette{
		0x202124,
		0x34a853,
		0x4285f4,
		0x5f6368,
		0xe8eaed,
		0xea4335,
		0xfbbc04,
		0xffffff,
	}
)

func GetPalette() (sp simplecolor.SimplePalette) {
	once.Do(func() {
		sort.Sort(colors)
	})
	return colors
}
