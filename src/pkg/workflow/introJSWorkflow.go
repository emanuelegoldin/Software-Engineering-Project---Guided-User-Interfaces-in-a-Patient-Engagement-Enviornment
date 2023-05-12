package workflow

// IntroJSWorkflow is a struct that represents the IntroJS javascript code that will be generated.
type IntroJSWorkflow struct {
	WorkflowId  WorkflowId        `json:"workflow-id"`
	Name        map[string]string `json:"name"`
	Description map[string]string `json:"description"`
	Steps       []IntroJSStep     `json:"steps"`
	NextLabel   string            `json:"nextLabel"`
	PrevLabel   string            `json:"prevLabel"`
	DoneLabel   string            `json:"doneLabel"`
}
