package maze_builder

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"grillo.pacman/entities"
)

const (
	wallSize      = 36
	numberOfCells = 25
	pacmanSpeed   = float32(1.5)
)

var maze [][]entities.Element
var elements map[entities.Element]entities.LiveElement

func BuildMaze() {
	var input MazeInput = &MazeInputByFile{}

	maze, elements = input.SelectMaze()
	entities.StartGameEngine(elements)
	ebiten.SetWindowSize(numberOfCells*wallSize, numberOfCells*wallSize)
	ebiten.SetWindowTitle("Pacman")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}

type Game struct{}

func (g *Game) Update() error {
	pacman := entities.PacmanEntity
	var direction entities.Direction = entities.Stopped

	if inpututil.IsKeyJustReleased(ebiten.KeyArrowRight) {
		if !entities.IsWall(maze[pacman.LiveElementAttributes.PosY][pacman.LiveElementAttributes.PosX+1]) {
			direction = entities.Right
		}
	}
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowLeft) {
		if !entities.IsWall(maze[pacman.LiveElementAttributes.PosY][pacman.LiveElementAttributes.PosX-1]) {
			direction = entities.Left
		}
	}
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowUp) {
		if !entities.IsWall(maze[pacman.LiveElementAttributes.PosY-1][pacman.LiveElementAttributes.PosX]) {
			direction = entities.Up
		}
	}
	if inpututil.IsKeyJustReleased(ebiten.KeyArrowDown) {
		if !entities.IsWall(maze[pacman.LiveElementAttributes.PosY+1][pacman.LiveElementAttributes.PosX]) {
			direction = entities.Down
		}
	}
	if direction != entities.Stopped {
		pacman.UpdatePacmanDirection(direction)
	}
	entities.PacmanEntity = pacman
	return nil
}

func (g *Game) Layout(w, h int) (int, int) { return w, h }

// Draw draws the maze and its elements on the screen.
func (g *Game) Draw(screen *ebiten.Image) {
	entities.WakeUpGhost()
	if ghost := entities.CheckCollisionWithGhost(); ghost != nil {
		if ghost.IsScared {
			entities.ResetScaredGhost(maze, *ghost)
		} else {
			entities.ResetMaze(maze)
		}
	}
	for i, row := range maze {
		for j, element := range row {
			drawElement(screen, i, j, element)
		}
	}
}

// drawElement dispatches drawing logic for each maze element.
func drawElement(screen *ebiten.Image, i, j int, element entities.Element) {
	switch {
	case entities.IsWall(element):
		entities.DrawWall(screen, i, j, element)
	case element == entities.PacmanElement:
		pacman := entities.PacmanEntity
		pacman.DrawPacman(maze, screen, i, j)
		entities.PacmanEntity = pacman
	case entities.IsGhost(element):
		ghost := entities.Ghosts[element]
		ghost.DrawGhost(maze, screen, element, i, j)
		entities.Ghosts[element] = ghost
	case element == entities.Food:
		entities.DrawFood(screen, i, j)
	case element == entities.Fruit:
		entities.DrawFruit(screen, i, j)
	}
}
