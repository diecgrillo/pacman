package maze_builder

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var pacmanColor = color.RGBA{255, 255, 51, 255}

var mouthOpeningWidth = float32(0.0)
var pacmanPadding = float32(0.0)

const (
	pacmanRadius    = ElementSize / 2
	pacmanEyeSize   = 4
	pacmanPupilSize = 1
)

func DrawPacman(screen *ebiten.Image, i, j int) {
	cx := float32(j*wallSize) + ElementPadding
	cy := float32(i*wallSize) + ElementPadding

	var cx1, cy1, cx2, cy2, xPacmanEyePadding, yPacmanEyePadding float32
	shouldUpdatePacmanPosition := true

	switch elements[Pacman].direction {
	case Right, Stopped:
		cx = cx + pacmanPadding
		cx1 = cx + ElementPadding
		cy1 = cy + ElementPadding - mouthOpeningWidth
		cx2 = cx + ElementPadding
		cy2 = cy - ElementPadding + mouthOpeningWidth
		xPacmanEyePadding = cx + 2
		yPacmanEyePadding = cy - 9
		if isWall(maze[elements[Pacman].posY][elements[Pacman].posX+1]) || elements[Pacman].direction == Stopped {
			shouldUpdatePacmanPosition = false
		}
	case Left:
		cx = cx - pacmanPadding
		cx1 = cx - ElementPadding
		cy1 = cy + ElementPadding - mouthOpeningWidth
		cx2 = cx - ElementPadding
		cy2 = cy - ElementPadding + mouthOpeningWidth
		xPacmanEyePadding = cx - 2
		yPacmanEyePadding = cy - 9
		if isWall(maze[elements[Pacman].posY][elements[Pacman].posX-1]) {
			shouldUpdatePacmanPosition = false
		}
	case Up:
		cy = cy - pacmanPadding
		cx1 = cx + ElementPadding - mouthOpeningWidth
		cy1 = cy - ElementPadding
		cx2 = cx - ElementPadding + mouthOpeningWidth
		cy2 = cy - ElementPadding
		xPacmanEyePadding = cx - 9
		yPacmanEyePadding = cy + 2
		if isWall(maze[elements[Pacman].posY-1][elements[Pacman].posX]) {
			shouldUpdatePacmanPosition = false
		}
	case Down:
		cy = cy + pacmanPadding
		cx1 = cx + ElementPadding - mouthOpeningWidth
		cy1 = cy + ElementPadding
		cx2 = cx - ElementPadding + mouthOpeningWidth
		cy2 = cy + ElementPadding
		xPacmanEyePadding = cx + 9
		yPacmanEyePadding = cy - 2
		if isWall(maze[elements[Pacman].posY+1][elements[Pacman].posX]) {
			shouldUpdatePacmanPosition = false
		}
	}

	drawPacmanBody(screen, cx, cy)
	drawPacmanEyes(screen, xPacmanEyePadding, yPacmanEyePadding)
	drawPacmanMouth(screen, cx, cy, cx1, cy1, cx2, cy2)

	if shouldUpdatePacmanPosition {
		updatePacmanPosition()
	}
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

func updatePacmanPosition() {
	if pacmanPadding < wallSize {
		pacmanPadding = pacmanPadding + pacmanSpeed
	} else {
		pacmanPadding = 0
		le := elements[Pacman]
		maze[elements[Pacman].posY][elements[Pacman].posX] = Empty
		switch elements[Pacman].direction {
		case Right:
			// Check if is teleport
			if elements[Pacman].posX+1 == numberOfCells-2 {
				maze[elements[Pacman].posY][1] = Pacman
				le.posX = 1
			} else {
				maze[elements[Pacman].posY][elements[Pacman].posX+1] = Pacman
				le.posX++
			}
		case Left:
			// Check if is teleport
			if elements[Pacman].posX-1 == 1 {
				maze[elements[Pacman].posY][numberOfCells-2] = Pacman
				le.posX = numberOfCells - 2
			} else {
				maze[elements[Pacman].posY][elements[Pacman].posX-1] = Pacman
				le.posX--
			}
		case Up:
			// Check if is teleport
			if elements[Pacman].posY-1 == 1 {
				maze[numberOfCells-2][elements[Pacman].posX] = Pacman
				le.posY = numberOfCells - 2
			} else {
				maze[elements[Pacman].posY-1][elements[Pacman].posX] = Pacman
				le.posY--
			}
		case Down:
			// Check if is teleport
			if elements[Pacman].posY+1 == numberOfCells-2 {
				maze[1][elements[Pacman].posX] = Pacman
				le.posY = 1
			} else {
				maze[elements[Pacman].posY+1][elements[Pacman].posX] = Pacman
				le.posY++
			}
		}
		elements[Pacman] = le
	}
}
