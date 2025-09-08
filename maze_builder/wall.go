package maze_builder

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	wallWidth    = 18
	wallPosition = (ElementSize - wallWidth) / 2
)

var wallColor = color.RGBA{0, 0, 255, 255}

type Wall struct {
}

func DrawWall(screen *ebiten.Image, i, j int, element Element) {
	posX := float32(j * ElementSize)
	posY := float32(i * ElementSize)
	switch element {
	case HorizontalWall:
		drawHorizontalWall(screen, posX, posY)
	case VerticalWall:
		drawVerticalWall(screen, posX, posY)
	case TopRightCorner:
		drawTopRightCorner(screen, posX, posY)
	case TopLeftCorner:
		drawTopLeftCorner(screen, posX, posY)
	case BottomLeftCorner:
		drawBottomLeftCorner(screen, posX, posY)
	case BottomRightCorner:
		drawBottomRightCorner(screen, posX, posY)
	case TTopWall:
		drawTTopWall(screen, posX, posY)
	case TBottomWall:
		drawTBottomWall(screen, posX, posY)
	case TLeftWall:
		drawTLeftWall(screen, posX, posY)
	case TRightWall:
		drawTRightWall(screen, posX, posY)
	case Square:
		drawSquare(screen, posX, posY)
	}
}

func drawHorizontalWall(screen *ebiten.Image, posX, posY float32) {
	x0 := posX
	x1 := posX + ElementSize
	y0 := posY + ElementPadding
	y1 := y0
	draw(screen, x0, x1, y0, y1)
}

func drawVerticalWall(screen *ebiten.Image, posX, posY float32) {
	x0 := posX + ElementPadding
	x1 := x0
	y0 := posY
	y1 := y0 + ElementSize
	draw(screen, x0, x1, y0, y1)
}

func drawTopRightCorner(screen *ebiten.Image, posX, posY float32) {
	x0 := posX
	x1 := posX + ElementSize - wallPosition
	y0 := posY + ElementPadding
	y1 := y0
	draw(screen, x0, x1, y0, y1)

	x0 = posX + ElementPadding
	x1 = x0
	y0 = posY + wallPosition
	y1 = posY + ElementSize
	draw(screen, x0, x1, y0, y1)
}

func drawTopLeftCorner(screen *ebiten.Image, posX, posY float32) {
	x0 := posX + wallPosition
	x1 := posX + ElementSize
	y0 := posY + ElementPadding
	y1 := y0
	draw(screen, x0, x1, y0, y1)
	x0 = posX + ElementPadding
	x1 = x0
	y0 = posY + wallPosition
	y1 = posY + ElementSize
	draw(screen, x0, x1, y0, y1)
}

func drawBottomLeftCorner(screen *ebiten.Image, posX, posY float32) {
	x0 := posX + wallPosition
	x1 := posX + ElementSize
	y0 := posY + ElementPadding
	y1 := y0
	draw(screen, x0, x1, y0, y1)
	x0 = posX + ElementPadding
	x1 = x0
	y0 = posY
	y1 = y0 + ElementSize - wallPosition
	draw(screen, x0, x1, y0, y1)
}

func drawBottomRightCorner(screen *ebiten.Image, posX, posY float32) {
	x0 := posX
	x1 := posX + ElementSize - wallPosition
	y0 := posY + ElementPadding
	y1 := y0
	draw(screen, x0, x1, y0, y1)
	x0 = posX + ElementPadding
	x1 = x0
	y0 = posY
	y1 = y0 + ElementSize - wallPosition
	draw(screen, x0, x1, y0, y1)
}

func drawTTopWall(screen *ebiten.Image, posX, posY float32) {
	drawTopLeftCorner(screen, posX, posY)
	drawTopRightCorner(screen, posX, posY)
}

func drawTBottomWall(screen *ebiten.Image, posX, posY float32) {
	drawBottomLeftCorner(screen, posX, posY)
	drawBottomRightCorner(screen, posX, posY)
}

func drawTLeftWall(screen *ebiten.Image, posX, posY float32) {
	drawTopLeftCorner(screen, posX, posY)
	drawBottomLeftCorner(screen, posX, posY)
}

func drawTRightWall(screen *ebiten.Image, posX, posY float32) {
	drawTopRightCorner(screen, posX, posY)
	drawBottomRightCorner(screen, posX, posY)
}

func drawSquare(screen *ebiten.Image, posX, posY float32) {
	x0 := posX + wallPosition
	x1 := posX + wallPosition + wallWidth
	y0 := posY + ElementPadding
	y1 := posY + ElementPadding
	draw(screen, x0, x1, y0, y1)
}

func draw(screen *ebiten.Image, x0, x1, y0, y1 float32) {
	vector.StrokeLine(
		screen,
		x0,
		y0,
		x1,
		y1,
		wallWidth,
		wallColor,
		false,
	)
}
