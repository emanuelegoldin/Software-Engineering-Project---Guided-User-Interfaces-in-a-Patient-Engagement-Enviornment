package structs

// Workflow is a struct that contains the information from a user generated custom workflow.
type Workflow struct {
	WorkflowId  WorkflowId        `json:"workflow-id"`
	Name        string            `json:"name"`
	Description map[string]string `json:"description"`
	Steps       []Step            `json:"steps"`
	Labels      Labels            `json:"labels"`
}
