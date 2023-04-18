package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Position string

const (
	Right  Position = "right"
	Left   Position = "left"
	Top    Position = "top"
	Bottom Position = "bottom"
)

type Step struct {
	OnChange        string
	ElementSelector string
	Title           string
	Description     string
	Position        Position
	Step            int
	Labels          map[string]string
}

type Workflow struct {
	Name        string
	Description string
	Steps       []Step
}

// GenerateIntroJSCode returns JavaScript code for the workflow
// that is compatible with intro.js.
func (w *Workflow) GenerateIntroJSCode() string {
	// Define a struct to represent a step in intro.js format
	type IntroJSStep struct {
		Intro        string   `json:"intro"`
		Element      string   `json:"element"`
		Position     Position `json:"position"`
		Step         int      `json:"step"`
		TooltipClass string   `json:"tooltipClass"`
	}

	// Create a slice to hold the intro.js steps
	var introJSSteps []IntroJSStep

	// Convert each workflow step to an intro.js step
	for _, step := range w.Steps {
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
        steps: %s
    });
    intro.start();`, string(stepsJSON))

	return jsCode
}

// can be tested here: http://jsfiddle.net/umi/woxewfag/

func main() {
	// Create a test workflow
	workflow := Workflow{
		Name:        "Some Workflow",
		Description: "Communication is key",
		Steps: []Step{
			{
				OnChange:        "some onchange event",
				ElementSelector: "#some-element",
				Title:           "Step 1",
				Description:     "Description of step 1",
				Position:        Right,
				Step:            1,
				Labels: map[string]string{
					"next":     ">",
					"previous": "<",
				},
			},
			{
				OnChange:        "some other onchange event",
				ElementSelector: "#another-element",
				Title:           "Step 2",
				Description:     "Description of step 2",
				Position:        Bottom,
				Step:            2,
				Labels:          nil,
			},
		},
	}

	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	introJSCode := workflow.GenerateIntroJSCode()

	// print the intro.js code
	fmt.Println(introJSCode)
}
