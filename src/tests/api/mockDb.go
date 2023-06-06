package api

import (
	"errors"
	"src/pkg/hint"
	"src/pkg/workflow"
)

type mockDB struct {
	ReturnError bool
}

func NewMockDB() *mockDB {
	return &mockDB{
		ReturnError: false,
	}
}

func (db *mockDB) returnFunction() error {
	if db.ReturnError {
		return errors.New("error")
	}
	return nil
}

func (db *mockDB) Connect() error {
	return db.returnFunction()
}

func (db *mockDB) CloseConnection() {}

func (db *mockDB) CreateWorkflow(workflow.Workflow) error {
	return db.returnFunction()
}

func (db *mockDB) CreateHint(hint.Hint) error {
	return db.returnFunction()
}

func (db *mockDB) GetAllWorkflows() ([]workflow.Workflow, error) {
	return nil, db.returnFunction()
}

func (db *mockDB) GetAllWorkflowsInfo() ([]workflow.WorkflowInfo, error) {
	return nil, db.returnFunction()
}

func (db *mockDB) GetWorkflowById(workflow.WorkflowId) (workflow.Workflow, error) {
	return workflow.Workflow{}, db.returnFunction()
}

func (db *mockDB) GetWorkflowByIdAndLanguage(workflow.WorkflowId, string) (workflow.Workflow, error) {
	return workflow.Workflow{}, db.returnFunction()
}

func (db *mockDB) GetAllHints() ([]hint.Hint, error) {
	return nil, db.returnFunction()
}

func (db *mockDB) GetAllHintsInfo() ([]hint.HintInfo, error) {
	return nil, db.returnFunction()
}

func (db *mockDB) GetHintById(hint.HintId) (hint.Hint, error) {
	return hint.Hint{}, db.returnFunction()
}

func (db *mockDB) GetHintByIdAndLanguage(hint.HintId, string) (hint.Hint, error) {
	return hint.Hint{}, db.returnFunction()
}

func (db *mockDB) ReplaceWorkflow(workflow.Workflow) error {
	return db.returnFunction()
}

func (db *mockDB) ReplaceHint(hint.Hint) error {
	return db.returnFunction()
}

func (db *mockDB) DeleteWorkflow(workflow.WorkflowId) error {
	return db.returnFunction()
}

func (db *mockDB) DeleteHint(hint.HintId) error {
	return db.returnFunction()
}
