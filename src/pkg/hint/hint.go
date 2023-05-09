package hint

import (
	load "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/utils"
)

type Hint struct {
	Hints  []HintElement
	HintId HintId `json:"id"`
}

func FromFile(filePath string) Hint {
	return load.FromFile[Hint](filePath)
}
