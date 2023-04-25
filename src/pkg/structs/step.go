package structs

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"

type Step struct {
	OnChange        string
	ElementSelector string
	Title           map[string]string
	Description     map[string]string
	Position        enums.TooltipPosition
	Step            int
	Labels          map[string]string
}
