package workflow

type TooltipPosition string

// default is bottom
const (
	Top                 TooltipPosition = "top"
	Left                TooltipPosition = "left"
	Right               TooltipPosition = "right"
	Bottom              TooltipPosition = "bottom"
	BottomLeftAligned   TooltipPosition = "bottom-left-aligned"
	BottomMiddleAligned TooltipPosition = "bottom-middle-aligned"
	BottomRightAligned  TooltipPosition = "bottom-right-aligned"
)
