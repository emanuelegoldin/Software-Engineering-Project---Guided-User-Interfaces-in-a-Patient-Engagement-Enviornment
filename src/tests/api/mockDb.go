package api

import (
	"errors"
	"src/pkg/hint"
	"src/pkg/structs"
	"src/pkg/workflow"
)

type mockDB struct {
	ReturnError bool
}

func (db *mockDB) WorkflowByIdExists(id structs.Id) (bool, error) {
	if id.PageLocation == "existing" {
		return true, db.returnFunction()
	}
	return false, db.returnFunction()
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

func (db *mockDB) GetWorkflowById(structs.Id) (workflow.Workflow, error) {
	return workflow.Workflow{}, db.returnFunction()
}

func (db *mockDB) GetWorkflowByIdAndLanguage(structs.Id, string) (workflow.Workflow, error) {
	return workflow.Workflow{}, db.returnFunction()
}

func (db *mockDB) GetAllHints() ([]hint.Hint, error) {
	return nil, db.returnFunction()
}

func (db *mockDB) GetAllHintsInfo() ([]hint.HintInfo, error) {
	return nil, db.returnFunction()
}

func (db *mockDB) GetHintById(structs.Id) (hint.Hint, error) {
	return hint.Hint{}, db.returnFunction()
}

func (db *mockDB) GetHintByIdAndLanguage(structs.Id, string) (hint.Hint, error) {
	return hint.Hint{}, db.returnFunction()
}

func (db *mockDB) ReplaceWorkflow(workflow.Workflow) error {
	return db.returnFunction()
}

func (db *mockDB) ReplaceHint(hint.Hint) error {
	return db.returnFunction()
}

func (db *mockDB) DeleteWorkflow(structs.Id) error {
	return db.returnFunction()
}

func (db *mockDB) DeleteHint(structs.Id) error {
	return db.returnFunction()
}
