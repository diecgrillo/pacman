package entities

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

var ghostScaredColor = color.RGBA{128, 128, 128, 255}

const (
	ghostEyesRadius  = 6
	ghostPupilRadius = 2
	ghostSpeed       = float32(1.0)
	ghostScaredSpeed = float32(0.5)
)

type Ghost struct {
	element               Element
	liveElementAttributes LiveElement
	ghostSpeed            float32
	path                  [][]int
	pathIndex             int
	IsWaiting             bool
	IsScared              bool
}

func (g *Ghost) DrawGhost(maze [][]Element, screen *ebiten.Image, element Element, i, j int) {
	// Ghost body
	var cx, cy float32
	le := g.liveElementAttributes
	switch le.Direction {
	case Right:
		cx = float32(j*ElementSize) + ElementPadding + le.Padding
		cy = float32(i*ElementSize) + ElementPadding
	case Left:
		cx = float32(j*ElementSize) + ElementPadding - le.Padding
		cy = float32(i*ElementSize) + ElementPadding
	case Down:
		cx = float32(j*ElementSize) + ElementPadding
		cy = float32(i*ElementSize) + ElementPadding + le.Padding
	case Up:
		cx = float32(j*ElementSize) + ElementPadding
		cy = float32(i*ElementSize) + ElementPadding - le.Padding
	case Stopped:
		cx = float32(j*ElementSize) + ElementPadding
		cy = float32(i*ElementSize) + ElementPadding
	}

	// Ghost eyes
	drawGhostBody(screen, element, cx, cy, g.IsScared)
	drawGhostEyes(screen, cx, cy)
	g.decideGhostPath(maze)
}

func (g *Ghost) updateGhostPosition(maze [][]Element) bool {
	x := g.path[g.pathIndex][0]
	y := g.path[g.pathIndex][1]
	var speed float32
	if g.IsScared {
		speed = ghostScaredSpeed
	} else {
		speed = ghostSpeed
	}
	le := g.liveElementAttributes

	le.Direction = g.refreshDirection(x, y)

	if le.Padding < ElementSize {
		le.Padding = le.Padding + speed
		g.liveElementAttributes = le
		return false
	} else {
		le.Padding = 0
		maze[le.PosY][le.PosX] = le.PreviusElement
		le.PreviusElement = maze[y][x]
		maze[y][x] = g.element
		le.PosX = x
		le.PosY = y
		g.liveElementAttributes = le
		return true
	}
}

func (g *Ghost) refreshDirection(x, y int) Direction {
	var direction Direction

	le := g.liveElementAttributes

	if x > le.PosX {
		direction = Right
	} else if x < le.PosX {
		direction = Left
	} else if y > le.PosY {
		direction = Down
	} else if y < le.PosY {
		direction = Up
	} else {
		direction = Stopped
	}
	return direction
}

func drawGhostBody(screen *ebiten.Image, element Element, cx, cy float32, IsScared bool) {
	var color color.Color
	if IsScared {
		color = ghostScaredColor
	} else {
		color = ghostColor[element]
	}
	vector.DrawFilledRect(
		screen,
		cx-ElementPadding+2,
		cy,
		ElementSize-2,
		ElementSize/2,
		color,
		false,
	)
	vector.DrawFilledCircle(
		screen,
		cx+1,
		cy,
		(ElementSize/2)-1,
		color,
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

func (g *Ghost) decideGhostPath(maze [][]Element) {
	if !g.IsWaiting {
		liveElementAttributes := g.liveElementAttributes
		if g.pathIndex < 0 {
			x, y := PickRandomPosition(maze)
			g.path = Dijkstra(maze, liveElementAttributes.PosX, liveElementAttributes.PosY, x, y)
			g.pathIndex = len(g.path) - 1
		} else if g.pathIndex >= 0 {
			if g.updateGhostPosition(maze) {
				if g.IsScared && g.liveElementAttributes.PosX == g.liveElementAttributes.StartPosX && g.liveElementAttributes.PosY == g.liveElementAttributes.StartPosY {
					g.IsScared = false
				}
				g.pathIndex--
			}
		}
	}
}

func (g *Ghost) ResetGhost() {
	g.IsScared = false
	g.pathIndex = -1
	g.IsWaiting = true
	g.path = nil
	g.liveElementAttributes = LiveElement{
		PosX:           g.liveElementAttributes.StartPosX,
		PosY:           g.liveElementAttributes.StartPosY,
		Direction:      Stopped,
		Padding:        0.0,
		PreviusElement: Empty,
	}
}
