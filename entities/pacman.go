package entities

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var pacmanColor = color.RGBA{255, 255, 51, 255}

var mouthOpeningWidth = float32(0.0)
var whiteImg = ebiten.NewImage(1, 1)

const (
	pacmanRadius    = ElementSize / 2
	pacmanEyeSize   = 4
	pacmanPupilSize = 1
)

type Pacman struct {
	LiveElementAttributes LiveElement
	pacmanPadding         float32
	pacmanSpeed           float32
}

func init() {
	whiteImg.Fill(color.White)
}

func (p *Pacman) DrawPacman(maze [][]Element, screen *ebiten.Image, i, j int) {
	cx := float32(j*ElementSize) + ElementPadding
	cy := float32(i*ElementSize) + ElementPadding

	var cx1, cy1, cx2, cy2, xPacmanEyePadding, yPacmanEyePadding float32
	var element Element

	switch p.LiveElementAttributes.Direction {
	case Right, Stopped:
		cx = cx + p.pacmanPadding
		cx1 = cx + ElementPadding
		cy1 = cy + ElementPadding - mouthOpeningWidth
		cx2 = cx + ElementPadding
		cy2 = cy - ElementPadding + mouthOpeningWidth
		xPacmanEyePadding = cx + 2
		yPacmanEyePadding = cy - 9
		element = maze[p.LiveElementAttributes.PosY][p.LiveElementAttributes.PosX+1]
	case Left:
		cx = cx - p.pacmanPadding
		cx1 = cx - ElementPadding
		cy1 = cy + ElementPadding - mouthOpeningWidth
		cx2 = cx - ElementPadding
		cy2 = cy - ElementPadding + mouthOpeningWidth
		xPacmanEyePadding = cx - 2
		yPacmanEyePadding = cy - 9
		element = maze[p.LiveElementAttributes.PosY][p.LiveElementAttributes.PosX-1]
	case Up:
		cy = cy - p.pacmanPadding
		cx1 = cx + ElementPadding - mouthOpeningWidth
		cy1 = cy - ElementPadding
		cx2 = cx - ElementPadding + mouthOpeningWidth
		cy2 = cy - ElementPadding
		xPacmanEyePadding = cx - 9
		yPacmanEyePadding = cy + 2
		element = maze[p.LiveElementAttributes.PosY-1][p.LiveElementAttributes.PosX]
	case Down:
		cy = cy + p.pacmanPadding
		cx1 = cx + ElementPadding - mouthOpeningWidth
		cy1 = cy + ElementPadding
		cx2 = cx - ElementPadding + mouthOpeningWidth
		cy2 = cy + ElementPadding
		xPacmanEyePadding = cx + 9
		yPacmanEyePadding = cy - 2
		element = maze[p.LiveElementAttributes.PosY+1][p.LiveElementAttributes.PosX]
	}

	drawPacmanBody(screen, cx, cy)
	drawPacmanEyes(screen, xPacmanEyePadding, yPacmanEyePadding)
	drawPacmanMouth(screen, cx, cy, cx1, cy1, cx2, cy2)

	if IsWall(element) || p.LiveElementAttributes.Direction == Stopped {
		return
	} else if element == Fruit {
		ScareGhosts(maze)
	}
	p.updatePacmanPosition(maze)
}

func drawPacmanEyes(screen *ebiten.Image, xPacmanEyePadding, yPacmanEyePadding float32) {
	vector.DrawFilledCircle(
		screen,
		xPacmanEyePadding,
		yPacmanEyePadding,
		pacmanEyeSize,
		color.RGBA{0, 0, 0, 255},
		false,
	)
	vector.DrawFilledCircle(
		screen,
		xPacmanEyePadding,
		yPacmanEyePadding,
		pacmanPupilSize,
		color.RGBA{255, 255, 255, 255},
		false,
	)
}

func drawPacmanMouth(screen *ebiten.Image, cx, cy, cx1, cy1, cx2, cy2 float32) {
	pr, pg, pb, pa := float32(0), float32(0), float32(0), float32(1)
	vs := []ebiten.Vertex{
		{DstX: cx, DstY: cy, ColorR: pr, ColorG: pg, ColorB: pb, ColorA: pa},
		{DstX: cx1, DstY: cy1, ColorR: pr, ColorG: pg, ColorB: pb, ColorA: pa},
		{DstX: cx2, DstY: cy2, ColorR: pr, ColorG: pg, ColorB: pb, ColorA: pa},
	}

	is := []uint16{0, 1, 2}
	op := &ebiten.DrawTrianglesOptions{AntiAlias: true}
	screen.DrawTriangles(vs, is, whiteImg, op)
	mouthOpeningWidth = mouthOpeningWidth + 0.5
	if mouthOpeningWidth > ElementPadding {
		mouthOpeningWidth = 0
	}
}

func drawPacmanBody(screen *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(
		screen,
		cx,
		cy,
		pacmanRadius,
		pacmanColor,
		false,
	)
}

func (p *Pacman) updatePacmanPosition(maze [][]Element) {
	numberOfCells := len(maze)
	if p.pacmanPadding < ElementSize {
		p.pacmanPadding = p.pacmanPadding + p.pacmanSpeed
	} else {
		p.pacmanPadding = 0
		le := p.LiveElementAttributes
		maze[p.LiveElementAttributes.PosY][p.LiveElementAttributes.PosX] = Empty
		switch p.LiveElementAttributes.Direction {
		case Right:
			// Check if is teleport
			if p.LiveElementAttributes.PosX+1 == numberOfCells-2 {
				maze[p.LiveElementAttributes.PosY][1] = PacmanElement
				le.PosX = 1
			} else {
				maze[p.LiveElementAttributes.PosY][p.LiveElementAttributes.PosX+1] = PacmanElement
				le.PosX++
			}
		case Left:
			// Check if is teleport
			if p.LiveElementAttributes.PosX-1 == 1 {
				maze[p.LiveElementAttributes.PosY][numberOfCells-2] = PacmanElement
				le.PosX = numberOfCells - 2
			} else {
				maze[p.LiveElementAttributes.PosY][p.LiveElementAttributes.PosX-1] = PacmanElement
				le.PosX--
			}
		case Up:
			// Check if is teleport
			if p.LiveElementAttributes.PosY-1 == 1 {
				maze[numberOfCells-2][p.LiveElementAttributes.PosX] = PacmanElement
				le.PosY = numberOfCells - 2
			} else {
				maze[p.LiveElementAttributes.PosY-1][p.LiveElementAttributes.PosX] = PacmanElement
				le.PosY--
			}
		case Down:
			// Check if is teleport
			if p.LiveElementAttributes.PosY+1 == numberOfCells-2 {
				maze[1][p.LiveElementAttributes.PosX] = PacmanElement
				le.PosY = 1
			} else {
				maze[p.LiveElementAttributes.PosY+1][p.LiveElementAttributes.PosX] = PacmanElement
				le.PosY++
			}
		}
		p.LiveElementAttributes = le
	}
}

func (p *Pacman) UpdatePacmanDirection(direction Direction) {
	p.LiveElementAttributes.Direction = direction
}

func (p *Pacman) ResetPacman() {
	p.pacmanPadding = 0.0
	p.LiveElementAttributes = LiveElement{
		PosX:           p.LiveElementAttributes.StartPosX,
		PosY:           p.LiveElementAttributes.StartPosY,
		StartPosX:      p.LiveElementAttributes.StartPosX,
		StartPosY:      p.LiveElementAttributes.StartPosY,
		Direction:      Stopped,
		Padding:        0.0,
		PreviusElement: Empty,
	}
}
