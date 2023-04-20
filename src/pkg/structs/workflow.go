package structs

type Workflow struct {
	WorkflowId  WorkflowId
	Name        string
	Description string
	Steps       []Step
}
