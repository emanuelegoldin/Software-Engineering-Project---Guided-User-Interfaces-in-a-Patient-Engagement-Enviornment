package database

import (
	"src/pkg/hint"
	"src/pkg/structs"
	"src/pkg/workflow"
)

// ReturnedStructure represents all the possible documents that can be retrieved from the database
type ReturnedStructure interface {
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
	GetWorkflowById(structs.Id) (workflow.Workflow, error)
	WorkflowByIdExists(structs.Id) (bool, error)
	GetWorkflowByIdAndLanguage(structs.Id, string) (workflow.Workflow, error)
	GetAllHints() ([]hint.Hint, error)
	GetAllHintsInfo() ([]hint.HintInfo, error)
	GetHintById(structs.Id) (hint.Hint, error)
	GetHintByIdAndLanguage(structs.Id, string) (hint.Hint, error)
	// Set methods
	ReplaceWorkflow(workflow.Workflow) error
	ReplaceHint(hint.Hint) error
	// Delete methods
	DeleteWorkflow(structs.Id) error
	DeleteHint(structs.Id) error
}
