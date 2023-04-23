package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type HintElement struct {
	PageLocation    string             `json:"page_location"`
	ElementSelector string             `json:"element-selector"`
	Title           string             `json:"title"`
	Description     string             `json:"description"`
	Position        enums.HintPosition `json:"position"`
	Step            int                `json:"step"`
}
