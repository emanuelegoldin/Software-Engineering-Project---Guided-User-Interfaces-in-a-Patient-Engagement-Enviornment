package introJS

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

// IntroJSStep is a struct that represents a step in the IntroJS javascript code that will be generated.
type IntroJSHint struct {
	Hint     string             `json:"hint"`
	Element  string             `json:"element"`
	Position enums.HintPosition `json:"hintPosition"`
}
