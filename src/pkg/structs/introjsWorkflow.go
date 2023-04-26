package structs

type IntroJsWorkflow struct {
	WorkflowId  WorkflowId        `json:"workflow-id"`
	Name        string            `json:"name"`
	Description map[string]string `json:"description"`
	Steps       []IntroJSStep     `json:"steps"`
	NextLabel   string            `json:"nextLabel"`
	PrevLabel   string            `json:"prevLabel"`
	DoneLabel   string            `json:"doneLabel"`
}
