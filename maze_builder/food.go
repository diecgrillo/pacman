package maze_builder

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var foodColor = color.RGBA{255, 255, 255, 255}

const (
	foodSize = 3
)

func DrawFood(screen *ebiten.Image, i, j int) {
	vector.DrawFilledCircle(
		screen,
		float32(j*wallSize)+ElementPadding,
		float32(i*wallSize)+ElementPadding,
		3,
		color.RGBA{255, 255, 255, 255},
		false,
	)
}
