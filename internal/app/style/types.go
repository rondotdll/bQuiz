package style

import (
	. "charm.land/lipgloss/v2"
)

type BoxSize struct {
	W, H int
}

type Alignment struct {
	X Position
	Y Position
}

var (
	LeftTop      = Alignment{Left, Top}
	CenterTop    = Alignment{Center, Top}
	RightTop     = Alignment{Right, Top}
	LeftCenter   = Alignment{Left, Center}
	CenterCenter = Alignment{Center, Center}
	RightCenter  = Alignment{Right, Center}
	LeftBottom   = Alignment{Left, Bottom}
	CenterBottom = Alignment{Center, Bottom}
	RightBottom  = Alignment{Right, Bottom}
)
