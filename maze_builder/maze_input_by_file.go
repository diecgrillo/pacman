package maze_builder

import (
	"log"
	"os"
)

type MazeInputByFile struct {
	maze     [numberOfCells][numberOfCells]Element
	elements map[Element]LiveElement
}

type LiveElement struct {
	element        Element
	posX, posY     int
	direction      Direction
	previusElement Element
	speed          float32
	padding        float32
}

func (m *MazeInputByFile) SelectMaze() ([numberOfCells][numberOfCells]Element, map[Element]LiveElement) {
	maze, err := os.ReadFile("maze.txt")
	elements := make(map[Element]LiveElement)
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
		if isLiveElement(element) {
			elements[element] = LiveElement{
				element:        element,
				posX:           j,
				posY:           i,
				direction:      Stopped,
				previusElement: Empty,
			}
		}
		j++
	}
	return m.maze, elements
}

func selectElement(char byte) Element {
	switch char {
	case '|':
		return VerticalWall
	case '_':
		return HorizontalWall
	case '/':
		return TopLeftCorner
	case '\\':
		return TopRightCorner
	case 'L':
		return BottomLeftCorner
	case '7':
		return BottomRightCorner
	case 'T':
		return TTopWall
	case 'A':
		return TBottomWall
	case '>':
		return TLeftWall
	case '<':
		return TRightWall
	case 'Q':
		return Square
	case 'X':
		return NullWall
	case 'C':
		return Pacman
	case 'G':
		return GreenGhost
	case 'P':
		return PinkGhost
	case 'O':
		return OrangeGhost
	case 'R':
		return RedGhost
	case '-':
		return Food
	case '*':
		return Fruit
	default:
		return Empty
	}
}
