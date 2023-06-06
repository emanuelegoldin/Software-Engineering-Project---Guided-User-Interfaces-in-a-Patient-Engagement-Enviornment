package database

import (
	"src/pkg/hint"
	"src/pkg/workflow"
)

// Document represents all the possible documents that can be retrieved from the database
type Document interface {
	workflow.Workflow | hint.Hint | workflow.WorkflowInfo | hint.HintInfo
}

// DB is the interface that wraps the basic methods to interact with the database
type DB interface {
	// Connection methods
	Connect() error
	CloseConnection()
	// Create methods
	CreateWorkflow(workflow.Workflow) error
	CreateHint(hint.Hint) error
	// Get methods
	GetAllWorkflows() ([]workflow.Workflow, error)
	GetAllWorkflowsInfo() ([]workflow.WorkflowInfo, error)
	GetWorkflowById(workflow.WorkflowId) (workflow.Workflow, error)
	GetWorkflowByIdAndLanguage(workflow.WorkflowId, string) (workflow.Workflow, error)
	GetAllHints() ([]hint.Hint, error)
	GetAllHintsInfo() ([]hint.HintInfo, error)
	GetHintById(hint.HintId) (hint.Hint, error)
	GetHintByIdAndLanguage(hint.HintId, string) (hint.Hint, error)
	// Set methods
	ReplaceWorkflow(workflow.Workflow) error
	ReplaceHint(hint.Hint) error
	// Delete methods
	DeleteWorkflow(workflow.WorkflowId) error
	DeleteHint(hint.HintId) error
}
