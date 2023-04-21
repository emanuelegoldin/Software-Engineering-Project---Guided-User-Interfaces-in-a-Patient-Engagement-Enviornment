package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type IntroJSHint struct {
	Hint     string             `json:"hint"`
	Element  string             `json:"element"`
	Position enums.HintPosition `json:"hintPosition"`
}
