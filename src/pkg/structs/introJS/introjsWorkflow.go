package introJS

import "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"

// IntroJsWorkflow is a struct that represents the IntroJS javascript code that will be generated.
type IntroJsWorkflow struct {
	WorkflowId  structs.WorkflowId `json:"workflow-id"`
	Name        string             `json:"name"`
	Description map[string]string  `json:"description"`
	Steps       []IntroJSStep      `json:"steps"`
	NextLabel   string             `json:"nextLabel"`
	PrevLabel   string             `json:"prevLabel"`
	DoneLabel   string             `json:"doneLabel"`
}
