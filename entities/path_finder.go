package entities

import (
	"math"
	"math/rand"
)

type Node struct {
	posX, posY int
}

func PickRandomPosition(maze [][]Element) (int, int) {
	positions := []Node{}
	for i, row := range maze {
		for j, element := range row {
			if !IsWall(element) {
				positions = append(positions, Node{posX: j, posY: i})
			}
		}
	}
	position := positions[rand.Intn(len(positions))]
	return position.posX, position.posY
}

func Dijkstra(maze [][]Element, startPosX, startPosY, endPosX, endPosY int) [][]int {
	visitedMap := make(map[Node]bool)
	unvisitedMap := make(map[Node]int)
	distMap := make(map[Node]int)
	previousMap := make(map[Node]Node)

	for i, row := range maze {
		for j, element := range row {
			if !IsWall(element) && (i != startPosY || j != startPosX) {
				unvisitedMap[Node{posX: j, posY: i}] = math.MaxInt32
				distMap[Node{posX: j, posY: i}] = math.MaxInt32
			}
		}
	}
	distMap[Node{posX: startPosX, posY: startPosY}] = 0

	currentNode := Node{posX: startPosX, posY: startPosY}
	for len(unvisitedMap) > 0 {
		delete(unvisitedMap, currentNode)
		visitedMap[currentNode] = true
		for _, neighbor := range getNeighbors(maze, currentNode.posX, currentNode.posY, visitedMap) {
			alt := distMap[currentNode] + 1
			if alt < distMap[neighbor] {
				distMap[neighbor] = alt
				previousMap[neighbor] = currentNode
			}
		}
		currentNode = nextNodeToVisit(distMap, unvisitedMap)
	}

	return buildPath(previousMap, startPosX, startPosY, endPosX, endPosY)
}

func buildPath(previousMap map[Node]Node, startPosX, startPosY, endPosX, endPosY int) [][]int {
	path := [][]int{}
	currentNode := Node{posX: endPosX, posY: endPosY}
	for currentNode != (Node{posX: startPosX, posY: startPosY}) {
		path = append(path, []int{currentNode.posX, currentNode.posY})
		currentNode = previousMap[currentNode]
	}
	return path
}

func nextNodeToVisit(distMap map[Node]int, unvisitedMap map[Node]int) Node {
	shortestDist := math.MaxInt32
	nextNode := Node{posX: math.MaxInt32, posY: math.MaxInt32}
	for node, dist := range distMap {
		if _, ok := unvisitedMap[node]; ok && dist < shortestDist {
			shortestDist = dist
			nextNode = node
		}
	}
	return nextNode
}

func getNeighbors(maze [][]Element, posX, posY int, visitedMap map[Node]bool) []Node {
	neighbors := []Node{}
	if _, ok := visitedMap[Node{posX: posX + 1, posY: posY}]; posX+1 < len(maze) && !IsWall(maze[posY][posX+1]) && !ok {
		neighbors = append(neighbors, Node{posX: posX + 1, posY: posY})
	}
	if _, ok := visitedMap[Node{posX: posX - 1, posY: posY}]; posX-1 >= 0 && !IsWall(maze[posY][posX-1]) && !ok {
		neighbors = append(neighbors, Node{posX: posX - 1, posY: posY})
	}
	if _, ok := visitedMap[Node{posX: posX, posY: posY + 1}]; posY+1 < len(maze) && !IsWall(maze[posY+1][posX]) && !ok {
		neighbors = append(neighbors, Node{posX: posX, posY: posY + 1})
	}
	if _, ok := visitedMap[Node{posX: posX, posY: posY - 1}]; posY-1 >= 0 && !IsWall(maze[posY-1][posX]) && !ok {
		neighbors = append(neighbors, Node{posX: posX, posY: posY - 1})
	}
	return neighbors
}
