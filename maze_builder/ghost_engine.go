package maze_builder

var timer int
var Ghosts map[Element]Ghost

func StartGhostEngine() {
	timer = 500
	Ghosts = map[Element]Ghost{
		GreenGhost:  {element: GreenGhost, ghostSpeed: 1.0, isWaiting: true, isScared: false, pathIndex: -1},
		PinkGhost:   {element: PinkGhost, ghostSpeed: 1.0, isWaiting: true, isScared: false, pathIndex: -1},
		RedGhost:    {element: RedGhost, ghostSpeed: 1.0, isWaiting: true, isScared: false, pathIndex: -1},
		OrangeGhost: {element: OrangeGhost, ghostSpeed: 1.0, isWaiting: true, isScared: false, pathIndex: -1},
	}
}
func WakeUpGhost() {
	if timer >= 1000 {
		timer = 0
		for _, ghost := range Ghosts {
			if ghost.isWaiting {
				ghost.isWaiting = false
				Ghosts[ghost.element] = ghost
				break
			}
		}
	}
	timer++
}

func DecideGhostPath(element Element) {
	ghost := Ghosts[element]
	if !ghost.isWaiting {
		liveElement := elements[element]
		if ghost.pathIndex < 0 {
			x, y := pickRandomPosition(maze)
			ghost.path = Dijkstra(maze, liveElement.posX, liveElement.posY, x, y)
			ghost.pathIndex = len(ghost.path) - 1
		} else if ghost.pathIndex >= 0 {
			if UpdateGhostPosition(element, ghost.path[ghost.pathIndex][0], ghost.path[ghost.pathIndex][1]) {
				ghost.pathIndex--
			}
		}
		Ghosts[element] = ghost
	}
}
