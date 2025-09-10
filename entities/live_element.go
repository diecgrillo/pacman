package entities

type LiveElement struct {
	Element              Element
	PosX, PosY           int
	StartPosX, StartPosY int
	Direction            Direction
	PreviusElement       Element
	Padding              float32
}
