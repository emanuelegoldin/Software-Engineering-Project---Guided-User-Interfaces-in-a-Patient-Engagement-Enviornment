package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type Hint struct {
	PageLocation    string
	ElementSelector string
	Title           string
	Description     string
	Position        enums.HintPosition
	Step            int
}
