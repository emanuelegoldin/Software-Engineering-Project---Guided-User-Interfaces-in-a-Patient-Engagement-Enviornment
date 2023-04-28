package workflow

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

// Step is a struct that represents a step from our custom workflows. These steps will later be converted to
// IntroJS steps using the IntroJSStep struct.
type Step struct {
	OnChange        string                `json:"on_change"`
	ElementSelector string                `json:"element-selector"`
	Title           map[string]string     `json:"title"`
	Description     map[string]string     `json:"description"`
	Position        enums.TooltipPosition `json:"position"`
	Step            int                   `json:"step"`
}
