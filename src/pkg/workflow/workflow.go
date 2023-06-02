package workflow

import (
	"fmt"
	"src/pkg/structs"
	load "src/pkg/utils"
)

// Workflow is a struct that contains the information from a user generated custom workflow.
type (
	Workflow struct {
		MongoID     string            `json:"_id" bson:"_id,omitempty"`
		WorkflowId  WorkflowId        `json:"id" bson:"id,omitempty"`
		Type        string            `json:"type" bson:"itemType,omitempty"`
		Name        map[string]string `json:"name" bson:"name,omitempty"`
		Description map[string]string `json:"description" bson:"description,omitempty"`
		Steps       []Step            `json:"steps" bson:"steps,omitempty"`
		Labels      structs.Labels    `json:"labels" bson:"labels,omitempty"`
	}

	WorkflowUpdateContent struct {
		WorkflowId  WorkflowId        `json:"id" bson:"id,omitempty"`
		Type        string            `json:"type" bson:"itemType,omitempty"`
		Name        map[string]string `json:"name" bson:"name,omitempty"`
		Description map[string]string `json:"description" bson:"description,omitempty"`
		Steps       []Step            `json:"steps" bson:"steps,omitempty"`
		Labels      structs.Labels    `json:"labels" bson:"labels,omitempty"`
	}
)

func (workflow Workflow) GenerateIntroJSCode(languageCode string) (string, error) {
	introJSSteps, err := getIntroJSStepsFromWorkflow(&workflow, languageCode)

	if err != nil {
		return "", err
	}

	introJsWorkflow := generateInternalIntroJSWorkflowRepresentation(&workflow, introJSSteps)

	// Generate the JavaScript code using a template
	tmpl, err := loadIntroJSGenerationTemplate()

	if err != nil {
		return "", err
	}

	jsCode, err := executeIntroJSTemplate(tmpl, introJsWorkflow)

	if err != nil {
		return "", err
	}

	return jsCode.String(), nil
}

func FromFile(filePath string) (Workflow, error) {
	return load.FromFile[Workflow](filePath)
}

func FromJson(content []byte) (Workflow, error) {
	return load.FromJson[Workflow](content)
}

func (w Workflow) CheckRequiredFields() error {
	err2 := checkRequiredFieldsInJsonRoot(w)
	if err2 != nil {
		return err2
	}

	err := checkWorkflowSteps(w)
	if err != nil {
		return err
	}

	return nil
}

func checkRequiredFieldsInJsonRoot(workflow Workflow) error {
	// check that the workflow contains all required fields
	if workflow.WorkflowId.PageLocation == "" || workflow.WorkflowId.StartElementClick == "" {
		return fmt.Errorf("malformed workflow: workflow is missing information in field 'id'")
	}

	if workflow.Name == nil || len(workflow.Name) == 0 {
		return fmt.Errorf("malformed workflow: workflow is missing information in field 'name'")
	}

	if workflow.Description == nil || len(workflow.Description) == 0 {
		return fmt.Errorf("malformed workflow: workflow is missing information in field 'description'")
	}

	if workflow.Type == "" {
		return fmt.Errorf("malformed workflow: workflow is missing information in field 'type'")
	}

	if workflow.Steps == nil {
		return fmt.Errorf("malformed workflow: workflow is missing information in field 'steps'")
	}

	if workflow.Labels.NextLabel == "" || workflow.Labels.PrevLabel == "" || workflow.Labels.DoneLabel == "" {
		return fmt.Errorf("malformed workflow: workflow is missing information in field 'labels'")
	}
	return nil
}

func checkWorkflowSteps(workflow Workflow) error {
	// for step in workflow steps
	for _, step := range workflow.Steps {
		if step.Title == nil || len(step.Title) == 0 {
			return fmt.Errorf("malformed workflow: workflow is missing information in field 'title'")
		}

		if step.Description == nil || len(step.Description) == 0 {
			return fmt.Errorf("malformed workflow: workflow is missing information in field 'description'")
		}

		if step.ElementSelector == "" {
			return fmt.Errorf("malformed workflow: workflow is missing information in field 'elementSelector'")
		}

		if step.Position == "" {
			return fmt.Errorf("malformed workflow: workflow is missing information in field 'position'")
		}

		if step.Step == 0 {
			return fmt.Errorf("malformed workflow: workflow is missing information in field 'step'")
		}
	}
	return nil
}

func (w Workflow) ErrParsing(err error) error {
	return fmt.Errorf("error parsing workflow: %w", err)
}

func (w Workflow) DropDBId() WorkflowUpdateContent {
	return WorkflowUpdateContent{
		WorkflowId:  w.WorkflowId,
		Type:        w.Type,
		Name:        w.Name,
		Description: w.Description,
		Steps:       w.Steps,
		Labels:      w.Labels,
	}
}
