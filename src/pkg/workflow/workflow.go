package workflow

import (
	"encoding/json"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	"os"
)

// Workflow is a struct that contains the information from a user generated custom workflow.
type Workflow struct {
	WorkflowId  WorkflowId        `json:"workflow-id"`
	Name        string            `json:"name"`
	Description map[string]string `json:"description"`
	Steps       []Step            `json:"steps"`
	Labels      structs.Labels    `json:"labels"`
}

func (workflow Workflow) GenerateIntroJSCode(languageCode string) string {
	introJSSteps := getIntroJSStepsFromWorkflow(&workflow, languageCode)

	introJsWorkflow := generateInternalIntroJSWorkflowRepresentation(&workflow, introJSSteps)

	// Generate the JavaScript code using a template
	tmpl, _ := loadIntroJSGenerationTemplate()

	jsCode := executeIntroJSTemplate(tmpl, introJsWorkflow)

	return jsCode.String()
}

func FromFile(filePath string) Workflow {
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return FromJson(string(jsonBytes))
}

func FromJson(content string) Workflow {
	var workflow Workflow
	err := json.Unmarshal([]byte(content), &workflow)
	if err != nil {
		panic(err)
	}
	return workflow
}
