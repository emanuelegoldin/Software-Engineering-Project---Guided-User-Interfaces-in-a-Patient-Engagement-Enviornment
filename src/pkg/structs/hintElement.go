package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type HintElement struct {
	PageLocation    string             `json:"page_location"`
	ElementSelector string             `json:"element-selector"`
	Title           map[string]string  `json:"title"`
	Description     map[string]string  `json:"description"`
	Position        enums.HintPosition `json:"position"`
	Step            int                `json:"step"`
}
