package entities

type Element int

const (
	VerticalWall Element = iota
	HorizontalWall
	TTopWall
	TBottomWall
	TLeftWall
	TRightWall
	Square
	NullWall
	TopRightCorner
	TopLeftCorner
	BottomRightCorner
	BottomLeftCorner
	PacmanElement
	GreenGhost
	PinkGhost
	RedGhost
	OrangeGhost
	Food
	Empty
	Fruit
)

const (
	ElementSize    = 36
	ElementPadding = ElementSize / 2
)

func IsLiveElement(element Element) bool {
	return element == PacmanElement || IsGhost(element)
}

func IsWall(element Element) bool {
	return element == HorizontalWall || element == VerticalWall || element == TTopWall || element == TBottomWall || element == TLeftWall || element == TRightWall || element == TopRightCorner || element == TopLeftCorner || element == BottomRightCorner || element == BottomLeftCorner || element == Square || element == NullWall
}

func IsGhost(element Element) bool {
	return element == GreenGhost || element == PinkGhost || element == RedGhost || element == OrangeGhost
}
