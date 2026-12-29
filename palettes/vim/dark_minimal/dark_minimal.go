// Package dark_minimal contains the color palette from the dark_minimal vim-airline theme.
package dark_minimal

import (
	"sort"
	"sync"

	"github.com/taigrr/simplecolorpalettes/simplecolor"
)

var (
	once   sync.Once
	colors = simplecolor.SimplePalette{
		0x00005f,
		0x202020,
		0x444444,
		0x9cffd3,
		0xdfff00,
		0xff0000,
		0xffffff,
	}
)

func GetPalette() (sp simplecolor.SimplePalette) {
	once.Do(func() {
		sort.Sort(colors)
	})
	return colors
}
