package workflow

import "errors"

// Returns all workflows
// An error with an error message is returned in case something went wrong
func GetAllWorkflows() ([]Workflow, error) {
	return nil, errors.New("Not implemented yet")
}

// Returns workflow with a given workflow id
// An error with an error message is returned in case something went wrong
func GetWorkflowById(WorkflowId WorkflowId) (Workflow, error) {
	return Workflow{}, errors.New("Not implemented yet")
}

// Returns a workflow with a given url in the given languge
// An error with an error message is returned in case something went wrong
func GetWorkflowForPage(language string, url string) (Workflow, error) {
	return Workflow{}, errors.New("Not implemented yet")
}

// Returns a workflow with the given start element
// An error with an error message is returned in case something went wrong
func GetWorkflowByStartElement(startElement string, language string, url string) (Workflow, error) {
	return Workflow{}, errors.New("Not implemented yet")
}

// Creates a workflow with the given json information
// An error with an error message is returned in case something went wrong
func CreateWorkflow(workflowContent string) (Workflow, error) {
	return Workflow{}, errors.New("Not implemented yet")
}

// Overwrites an already existing workflow with the given json information or creates a new one if
// the workflow does not exist already
// An error with an error message is returned in case something went wrong
func OverwriteWorkflow(workflowContent string) (Workflow, error) {
	return Workflow{}, errors.New("Not implemented yet")
}

// Deletes a workflow with the given start element and url
// An error with an error message is returned in case something went wrong
func DeleteWorkflowByStartElement(startElement string, url string) error {
	return errors.New("Not implemented yet")
}
