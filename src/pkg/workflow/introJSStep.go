package workflow

import "html/template"

// IntroJSStep is a struct that represents a step in the IntroJS javascript code that will be generated.8
type IntroJSStep struct {
	Title        string          `json:"title"`
	Intro        template.HTML   `json:"intro"`
	Element      template.HTML   `json:"element"`
	Position     TooltipPosition `json:"position"`
	Step         int             `json:"step"`
	TooltipClass string          `json:"tooltipClass"`
}
