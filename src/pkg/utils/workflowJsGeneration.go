package utils

import (
	"bytes"
	"encoding/json"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs/introJS"
	"html/template"
)

func GenerateWorkflowFromJson(content string) structs.Workflow {
	var workflow structs.Workflow
	err := json.Unmarshal([]byte(content), &workflow)
	if err != nil {
		panic(err)
	}
	return workflow
}

// GenerateIntroJSCode returns JavaScript code for the workflow
// that is compatible with intro.js.
func GenerateIntroJSCodeForWorkflow(workflow *structs.Workflow, languageCode string) string {

	// Convert each workflow step to an intro.js step
	introJSSteps := getIntroJSStepsFromWorkflow(workflow, languageCode)

	introJsWorkflow := generateInternalIntroJSWorkflowRepresentation(workflow, introJSSteps)

	// Generate the JavaScript code using a template
	tmpl, _ := loadIntroJSGenerationTemplate()

	jsCode := executeIntroJSTemplate(tmpl, introJsWorkflow)

	return jsCode.String()
}

func executeIntroJSTemplate(tmpl *template.Template, introJsWorkflow introJS.IntroJsWorkflow) bytes.Buffer {
	var jsCode bytes.Buffer
	err := tmpl.Execute(&jsCode, introJsWorkflow)
	if err != nil {
		panic(err)
	}
	return jsCode
}

func loadIntroJSGenerationTemplate() (*template.Template, error) {
	// TODO: Make this path relative to the main.go file
	tmpl, err := template.ParseFiles("src/pkg/utils/templates/introjs-workflow.tmpl")
	if err != nil {
		panic(err)
	}
	return tmpl, err
}

func generateInternalIntroJSWorkflowRepresentation(workflow *structs.Workflow, introJSSteps []introJS.IntroJSStep) introJS.IntroJsWorkflow {
	introJsWorkflow := introJS.IntroJsWorkflow{
		Steps:       introJSSteps,
		NextLabel:   workflow.Labels.NextLabel,
		PrevLabel:   workflow.Labels.PrevLabel,
		DoneLabel:   workflow.Labels.DoneLabel,
		Name:        workflow.Name,
		Description: workflow.Description,
		WorkflowId:  workflow.WorkflowId,
	}
	return introJsWorkflow
}

func getIntroJSStepsFromWorkflow(workflow *structs.Workflow, languageCode string) []introJS.IntroJSStep {
	// Create a slice to hold the intro.js steps
	var introJSSteps []introJS.IntroJSStep

	for _, step := range workflow.Steps {
		introJSStep := introJS.IntroJSStep{
			Intro:    step.Description[languageCode],
			Element:  step.ElementSelector,
			Position: step.Position,
			Step:     step.Step,
		}
		introJSSteps = append(introJSSteps, introJSStep)
	}
	return introJSSteps
}
