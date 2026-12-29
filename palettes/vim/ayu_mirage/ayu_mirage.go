// Package ayu_mirage contains the color palette from the ayu_mirage vim-airline theme.
package ayu_mirage

import (
	"sort"
	"sync"

	"github.com/taigrr/simplecolorpalettes/simplecolor"
)

var (
	once   sync.Once
	colors = simplecolor.SimplePalette{
		0x212733,
		0x80d4ff,
		0xbbe67e,
		0xe6e1cf,
		0xf07178,
		0xffae57,
	}
)

func GetPalette() (sp simplecolor.SimplePalette) {
	once.Do(func() {
		sort.Sort(colors)
	})
	return colors
}
