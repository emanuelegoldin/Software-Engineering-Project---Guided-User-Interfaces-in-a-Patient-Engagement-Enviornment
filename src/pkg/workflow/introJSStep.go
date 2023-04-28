package workflow

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

// IntroJSStep is a struct that represents a step in the IntroJS javascript code that will be generated.8
type IntroJSStep struct {
	Title        string                `json:"title"`
	Intro        string                `json:"intro"`
	Element      string                `json:"element"`
	Position     enums.TooltipPosition `json:"position"`
	Step         int                   `json:"step"`
	TooltipClass string                `json:"tooltipClass"`
}
