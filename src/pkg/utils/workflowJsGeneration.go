package utils

import (
	"encoding/json"
	"fmt"
	"strings"

	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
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

	// Create a slice to hold the intro.js steps
	var introJSSteps []structs.IntroJSStep

	// Convert each workflow step to an intro.js step
	for _, step := range workflow.Steps {
		introJSStep := structs.IntroJSStep{
			Intro:    step.Description[languageCode],
			Element:  step.ElementSelector,
			Position: step.Position,
			Step:     step.Step,
		}

		// Add labels to tooltipClass if they are defined
		if len(step.Labels) > 0 {
			var labels []string
			for key, value := range step.Labels {
				labels = append(labels, fmt.Sprintf("%s:%s", key, value))
			}
			introJSStep.TooltipClass = strings.Join(labels, " ")
		}

		introJSSteps = append(introJSSteps, introJSStep)
	}

	// Encode the intro.js steps as JSON
	stepsJSON, _ := json.Marshal(introJSSteps)

	// Generate the JavaScript code for intro.js
	jsCode := fmt.Sprintf(`var intro = introJs();
    intro.setOptions({
        steps:
        %s
    });
    intro.start();`, string(stepsJSON))

	return jsCode
}
