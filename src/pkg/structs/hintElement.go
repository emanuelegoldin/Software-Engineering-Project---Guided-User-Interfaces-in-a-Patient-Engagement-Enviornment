package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type HintElement struct {
	PageLocation    string
	ElementSelector string
	Title           string
	Description     string
	Position        enums.HintPosition
	Step            int
}
