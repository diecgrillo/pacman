package entities

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var fruitColor = color.RGBA{204, 0, 0, 255}

const (
	fruitSize = 6
)

func DrawFruit(screen *ebiten.Image, i, j int) {
	vector.DrawFilledCircle(
		screen,
		float32(j*ElementSize)+ElementPadding,
		float32(i*ElementSize)+ElementPadding,
		fruitSize,
		fruitColor,
		false,
	)
}
