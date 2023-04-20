package utils

import (
	"encoding/json"
	"fmt"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	"strings"
)

// GenerateIntroJSCode returns JavaScript code for the workflow
// that is compatible with intro.js.
func GenerateIntroJSCode(workflow *structs.Workflow) string {
	// Define a struct to represent a step in intro.js format
	type IntroJSStep struct {
		Intro        string         `json:"intro"`
		Element      string         `json:"element"`
		Position     enums.Position `json:"position"`
		Step         int            `json:"step"`
		TooltipClass string         `json:"tooltipClass"`
	}

	// Create a slice to hold the intro.js steps
	var introJSSteps []IntroJSStep

	// Convert each workflow step to an intro.js step
	for _, step := range workflow.Steps {
		introJSStep := IntroJSStep{
			Intro:    step.Description,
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
