package maze_builder

import "grillo.pacman/entities"

type MazeInput interface {
	SelectMaze() ([][]entities.Element, map[entities.Element]entities.LiveElement)
}
