package maze_builder

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	wallSize      = 36
	numberOfCells = 25
	pacmanSpeed   = float32(1.5)
)

var maze [numberOfCells][numberOfCells]Element
var elements map[Element]LiveElement

var whiteImg = ebiten.NewImage(1, 1)

func init() {
	whiteImg.Fill(color.White)
}

func BuildMaze() {
	var input MazeInput = &MazeInputByFile{}

	maze, elements = input.SelectMaze()
	StartGhostEngine()
	ebiten.SetWindowSize(numberOfCells*wallSize, numberOfCells*wallSize)
	ebiten.SetWindowTitle("Pacman")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}

type Game struct{}

func (g *Game) Update() error {
	le := elements[Pacman]
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowRight) {
		if !isWall(maze[elements[Pacman].posY][elements[Pacman].posX+1]) {
			le.direction = Right
		}
	}
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowLeft) {
		if !isWall(maze[elements[Pacman].posY][elements[Pacman].posX-1]) {
			le.direction = Left
		}
	}
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowUp) {
		if !isWall(maze[elements[Pacman].posY-1][elements[Pacman].posX]) {
			le.direction = Up
		}
	}
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowDown) {
		if !isWall(maze[elements[Pacman].posY+1][elements[Pacman].posX]) {
			le.direction = Down
		}
	}
	elements[Pacman] = le
	return nil
}

func (g *Game) Layout(w, h int) (int, int) { return w, h }

// Draw draws the maze and its elements on the screen.
func (g *Game) Draw(screen *ebiten.Image) {
	WakeUpGhost()
	for i, row := range maze {
		for j, element := range row {
			drawElement(screen, i, j, element)
		}
	}
}

// drawElement dispatches drawing logic for each maze element.
func drawElement(screen *ebiten.Image, i, j int, element Element) {
	switch {
	case isWall(element):
		DrawWall(screen, i, j, element)
	case element == Pacman:
		DrawPacman(screen, i, j)
	case isGhost(element):
		DrawGhost(screen, element, i, j)
		DecideGhostPath(element)
	case element == Food:
		DrawFood(screen, i, j)
	case element == Fruit:
		DrawFruit(screen, i, j)
	}
}
