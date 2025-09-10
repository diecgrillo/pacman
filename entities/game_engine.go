package entities

var timer int
var Ghosts map[Element]Ghost
var PacmanEntity *Pacman

func StartGameEngine(elements map[Element]LiveElement) {
	timer = 500
	Ghosts = map[Element]Ghost{
		GreenGhost:  {element: GreenGhost, liveElementAttributes: elements[GreenGhost], ghostSpeed: 1.0, IsWaiting: true, IsScared: false, pathIndex: -1},
		PinkGhost:   {element: PinkGhost, liveElementAttributes: elements[PinkGhost], ghostSpeed: 1.0, IsWaiting: true, IsScared: false, pathIndex: -1},
		RedGhost:    {element: RedGhost, liveElementAttributes: elements[RedGhost], ghostSpeed: 1.0, IsWaiting: true, IsScared: false, pathIndex: -1},
		OrangeGhost: {element: OrangeGhost, liveElementAttributes: elements[OrangeGhost], ghostSpeed: 1.0, IsWaiting: true, IsScared: false, pathIndex: -1},
	}
	PacmanEntity = &Pacman{LiveElementAttributes: elements[PacmanElement], pacmanPadding: 0.0, pacmanSpeed: 1.5}
}

func WakeUpGhost() {
	if timer >= 1000 {
		timer = 0
		for _, ghost := range Ghosts {
			if ghost.IsWaiting {
				ghost.IsWaiting = false
				Ghosts[ghost.element] = ghost
				break
			}
		}
	}
	timer++
}

func ScareGhosts(maze [][]Element) {
	for _, ghost := range Ghosts {
		if ghost.IsWaiting || ghost.IsScared {
			continue
		}
		ghost.IsScared = true
		ghost.path = Dijkstra(maze, ghost.liveElementAttributes.PosX, ghost.liveElementAttributes.PosY, ghost.liveElementAttributes.StartPosX, ghost.liveElementAttributes.StartPosY)
		ghost.pathIndex = len(ghost.path) - 1
		Ghosts[ghost.element] = ghost
	}
}

func CheckCollisionWithGhost() *Ghost {
	for _, ghost := range Ghosts {
		if ghost.liveElementAttributes.PosX == PacmanEntity.LiveElementAttributes.PosX && ghost.liveElementAttributes.PosY == PacmanEntity.LiveElementAttributes.PosY {
			return &ghost
		}
	}
	return nil
}

func ResetMaze(maze [][]Element) {
	for _, ghost := range Ghosts {
		if ghost.IsWaiting {
			continue
		}
		maze[ghost.liveElementAttributes.StartPosY][ghost.liveElementAttributes.StartPosX] = ghost.element
		maze[ghost.liveElementAttributes.PosY][ghost.liveElementAttributes.PosX] = ghost.liveElementAttributes.PreviusElement
		ghost.ResetGhost()
		Ghosts[ghost.element] = ghost
	}
	maze[PacmanEntity.LiveElementAttributes.PosY][PacmanEntity.LiveElementAttributes.PosX] = Empty
	maze[PacmanEntity.LiveElementAttributes.StartPosY][PacmanEntity.LiveElementAttributes.StartPosX] = PacmanElement
	PacmanEntity.ResetPacman()
}

func ResetScaredGhost(maze [][]Element, ghost Ghost) {
	maze[ghost.liveElementAttributes.StartPosY][ghost.liveElementAttributes.StartPosX] = ghost.element
	maze[ghost.liveElementAttributes.PosY][ghost.liveElementAttributes.PosX] = PacmanElement
	ghost.ResetGhost()
	Ghosts[ghost.element] = ghost
}
