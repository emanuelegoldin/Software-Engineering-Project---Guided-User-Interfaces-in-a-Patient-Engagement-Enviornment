package workflow

/*
When copying the JS code while debugging this file, an exception will be thrown:
"Document is not focused"
The reason for this is the following:
This error happens in Chrome when there is delay in writing to clipboard and user is not focusing on the window.
(see https://medium.com/nerd-for-tech/navigator-clipboard-api-b96be187df5d for reference)
A possible workaround would be to set a timer (contra productive if the user is not debugging)
*/
import (
	"bytes"
	"errors"
	"html/template"
)

const (
	workflowTemplate = `
	  document.addEventListener('DOMContentLoaded', function() {
      var startElement = document.getElementById("{{.StartElement}}");
      startElement.addEventListener('click', function() {
        showIntro();
      });

      function showIntro() {
		var intro = introJs();
			intro.setOptions({
				steps: [{{range .Steps}}
					{
						"title": "{{.Title}}",
						"intro": "{{.Intro}}",
						"element": "{{jsEscape .Element}}",
						"position": "{{.Position}}",
						"step": "{{.Step}}",
						"tooltipClass": "{{.TooltipClass}}"
					},{{end}}
				],
				nextLabel: "→",
				prevLabel: "←",
				doneLabel: "✓"
			});
			if (typeof startIntro === typeof Function) {
				startIntro(intro);
			} else {
				console.warn("startIntro function not found. Accessing input elements will be limited! Please include 'introjsExtensions.js' before this snippet!");
				intro.start();
			}
		  }
		});
	`
)

func executeIntroJSTemplate(tmpl *template.Template, introJsWorkflow IntroJSWorkflow) (bytes.Buffer, error) {
	var jsCode bytes.Buffer
	err := tmpl.Execute(&jsCode, introJsWorkflow)

	return jsCode, err
}

func loadIntroJSGenerationTemplate() (*template.Template, error) {

	tmpl, err := template.New("introJSWorkflow").Funcs(template.FuncMap{
		"jsEscape": func(s string) string {
			return template.JSEscapeString(s)
		},
	}).Parse(workflowTemplate)
	if err != nil {
		panic(err)
	}
	return tmpl, err
}

func generateInternalIntroJSWorkflowRepresentation(workflow *Workflow, introJSSteps []IntroJSStep) IntroJSWorkflow {
	introJsWorkflow := IntroJSWorkflow{
		Steps:        introJSSteps,
		NextLabel:    workflow.Labels.NextLabel,
		PrevLabel:    workflow.Labels.PrevLabel,
		DoneLabel:    workflow.Labels.DoneLabel,
		Name:         workflow.Name,
		Description:  workflow.Description,
		WorkflowId:   workflow.WorkflowId,
		StartElement: workflow.WorkflowId.StartElementClick,
	}
	return introJsWorkflow
}

func getIntroJSStepsFromWorkflow(workflow *Workflow, languageCode string) ([]IntroJSStep, error) {
	// Create a slice to hold the intro.js steps
	var introJSSteps []IntroJSStep

	if workflow == nil {
		return introJSSteps, errors.New("the workflow is nil")
	}

	if len(workflow.Steps) == 0 {
		return introJSSteps, errors.New("no steps in given workflow")
	}

	for _, step := range workflow.Steps {
		introJSStep := IntroJSStep{
			Title:    step.Title[languageCode],
			Intro:    step.Description[languageCode],
			Element:  step.ElementSelector,
			Position: step.Position,
			Step:     step.Step,
		}
		introJSSteps = append(introJSSteps, introJSStep)
	}
	return introJSSteps, nil
}
