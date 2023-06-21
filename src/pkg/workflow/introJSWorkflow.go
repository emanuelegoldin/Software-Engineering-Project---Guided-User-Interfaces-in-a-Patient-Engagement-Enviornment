package workflow

import (
	"html/template"
	"src/pkg/structs"
)

// IntroJSWorkflow is a struct that represents the IntroJS javascript code that will be generated.
type IntroJSWorkflow struct {
	WorkflowId   structs.Id    `json:"workflow-id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Steps        []IntroJSStep `json:"steps"`
	NextLabel    string        `json:"nextLabel"`
	PrevLabel    string        `json:"prevLabel"`
	DoneLabel    string        `json:"doneLabel"`
	StartElement template.HTML `json:"start-element"`
}
