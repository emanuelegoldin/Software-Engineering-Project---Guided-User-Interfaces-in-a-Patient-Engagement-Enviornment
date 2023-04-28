package workflow

import (
	"bytes"
	"html/template"
)

func executeIntroJSTemplate(tmpl *template.Template, introJsWorkflow IntroJSWorkflow) bytes.Buffer {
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

func generateInternalIntroJSWorkflowRepresentation(workflow *Workflow, introJSSteps []IntroJSStep) IntroJSWorkflow {
	introJsWorkflow := IntroJSWorkflow{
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

func getIntroJSStepsFromWorkflow(workflow *Workflow, languageCode string) []IntroJSStep {
	// Create a slice to hold the intro.js steps
	var introJSSteps []IntroJSStep

	for _, step := range workflow.Steps {
		introJSStep := IntroJSStep{
			Intro:    step.Description[languageCode],
			Element:  step.ElementSelector,
			Position: step.Position,
			Step:     step.Step,
		}
		introJSSteps = append(introJSSteps, introJSStep)
	}
	return introJSSteps
}
