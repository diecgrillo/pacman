package entities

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
		float32(j*ElementSize)+ElementPadding,
		float32(i*ElementSize)+ElementPadding,
		foodSize,
		foodColor,
		false,
	)
}
