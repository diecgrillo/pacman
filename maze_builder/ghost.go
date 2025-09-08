package maze_builder

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var ghostColor = map[Element]color.Color{
	GreenGhost:  color.RGBA{0, 255, 0, 255},
	PinkGhost:   color.RGBA{255, 0, 255, 255},
	RedGhost:    color.RGBA{255, 0, 0, 255},
	OrangeGhost: color.RGBA{255, 165, 0, 255},
}

var ghostEyesColor = color.RGBA{0, 0, 0, 255}
var ghostPupilColor = color.RGBA{255, 255, 255, 255}

const (
	ghostEyesRadius  = 6
	ghostPupilRadius = 2
	ghostSpeed       = float32(1.0)
)

type Ghost struct {
	element    Element
	ghostSpeed float32
	path       [][]int
	pathIndex  int
	isWaiting  bool
	isScared   bool
}

func DrawGhost(screen *ebiten.Image, element Element, i, j int) {
	// Ghost body
	var cx, cy float32
	le := elements[element]
	switch le.direction {
	case Right:
		cx = float32(j*wallSize) + ElementPadding + le.padding
		cy = float32(i*wallSize) + ElementPadding
	case Left:
		cx = float32(j*wallSize) + ElementPadding - le.padding
		cy = float32(i*wallSize) + ElementPadding
	case Down:
		cx = float32(j*wallSize) + ElementPadding
		cy = float32(i*wallSize) + ElementPadding + le.padding
	case Up:
		cx = float32(j*wallSize) + ElementPadding
		cy = float32(i*wallSize) + ElementPadding - le.padding
	case Stopped:
		cx = float32(j*wallSize) + ElementPadding
		cy = float32(i*wallSize) + ElementPadding
	}

	// Ghost eyes
	drawGhostBody(screen, element, cx, cy)
	drawGhostEyes(screen, cx, cy)
}

func UpdateGhostPosition(element Element, x, y int) bool {
	var direction Direction
	le := elements[element]
	if x > le.posX {
		direction = Right
	} else if x < le.posX {
		direction = Left
	} else if y > le.posY {
		direction = Down
	} else if y < le.posY {
		direction = Up
	} else {
		direction = Stopped
	}
	le.direction = direction
	if le.padding < wallSize {
		le.padding = le.padding + ghostSpeed
		elements[element] = le
		return false
	} else {
		le.padding = 0
		maze[le.posY][le.posX] = le.previusElement
		le.previusElement = maze[y][x]
		maze[y][x] = element
		le.posX = x
		le.posY = y
		elements[element] = le
		return true
	}
}

func drawGhostBody(screen *ebiten.Image, element Element, cx, cy float32) {
	vector.DrawFilledRect(
		screen,
		cx-ElementPadding+2,
		cy,
		wallSize-2,
		wallSize/2,
		ghostColor[element],
		false,
	)
	vector.DrawFilledCircle(
		screen,
		cx+1,
		cy,
		(wallSize/2)-1,
		ghostColor[element],
		false,
	)
}
func drawGhostEyes(screen *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(
		screen,
		cx-6,
		cy,
		ghostEyesRadius,
		ghostEyesColor,
		false,
	)
	vector.DrawFilledCircle(
		screen,
		cx+6,
		cy,
		ghostEyesRadius,
		ghostEyesColor,
		false,
	)
	vector.DrawFilledCircle(
		screen,
		cx-6-2,
		cy,
		ghostPupilRadius,
		ghostPupilColor,
		false,
	)
	vector.DrawFilledCircle(
		screen,
		cx+6-2,
		cy,
		ghostPupilRadius,
		ghostPupilColor,
		false,
	)
}
