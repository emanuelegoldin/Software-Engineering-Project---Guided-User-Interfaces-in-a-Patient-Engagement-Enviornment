package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type IntroJSStep struct {
	Intro        string                `json:"intro"`
	Element      string                `json:"element"`
	Position     enums.TooltipPosition `json:"position"`
	Step         int                   `json:"step"`
	TooltipClass string                `json:"tooltipClass"`
}
