package maze_builder

import (
	"log"
	"os"

	"grillo.pacman/entities"
)

type MazeInputByFile struct {
	maze [][]entities.Element
}

func (m *MazeInputByFile) init() {
	m.maze = make([][]entities.Element, numberOfCells)
	for i := range m.maze {
		m.maze[i] = make([]entities.Element, numberOfCells)
	}
}

func (m *MazeInputByFile) SelectMaze() ([][]entities.Element, map[entities.Element]entities.LiveElement) {
	m.init()
	maze, err := os.ReadFile("maze.txt")
	elements := make(map[entities.Element]entities.LiveElement)
	if err != nil {
		log.Fatal(err)
	}

	i, j := 0, 0

	for _, char := range maze {
		if char == '\n' {
			i++
			j = 0
			continue
		}
		element := selectElement(char)
		m.maze[i][j] = element
		if entities.IsLiveElement(element) {
			elements[element] = entities.LiveElement{
				Element:        element,
				PosX:           j,
				PosY:           i,
				StartPosX:      j,
				StartPosY:      i,
				Direction:      entities.Stopped,
				PreviusElement: entities.Empty,
			}
		}
		j++
	}
	return m.maze, elements
}

func selectElement(char byte) entities.Element {
	switch char {
	case '|':
		return entities.VerticalWall
	case '_':
		return entities.HorizontalWall
	case '/':
		return entities.TopLeftCorner
	case '\\':
		return entities.TopRightCorner
	case 'L':
		return entities.BottomLeftCorner
	case '7':
		return entities.BottomRightCorner
	case 'T':
		return entities.TTopWall
	case 'A':
		return entities.TBottomWall
	case '>':
		return entities.TLeftWall
	case '<':
		return entities.TRightWall
	case 'Q':
		return entities.Square
	case 'X':
		return entities.NullWall
	case 'C':
		return entities.PacmanElement
	case 'G':
		return entities.GreenGhost
	case 'P':
		return entities.PinkGhost
	case 'O':
		return entities.OrangeGhost
	case 'R':
		return entities.RedGhost
	case '-':
		return entities.Food
	case '*':
		return entities.Fruit
	default:
		return entities.Empty
	}
}
