package maze_builder

type MazeInput interface {
	SelectMaze() ([numberOfCells][numberOfCells]Element, map[Element]LiveElement)
}
