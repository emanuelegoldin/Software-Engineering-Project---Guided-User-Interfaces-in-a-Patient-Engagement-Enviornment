package hint

import (
	load "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/utils"
)

type Hint struct {
	HintId struct {
		PageLocation      string `json:"page-location"`
		StartElementClick string `json:"start-element-click"`
	} `json:"id"`
	Hints []HintElement
}

func FromFile(filePath string) Hint {
	return load.FromFile[Hint](filePath)
}
