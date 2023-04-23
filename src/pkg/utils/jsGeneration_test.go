package utils

import (
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	"testing"
)

type Workflow = structs.Workflow

type Step = structs.Step

func TestJavaScriptGeneration(t *testing.T) {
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
				Position:        enums.Right,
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
				Position:        enums.Bottom,
				Step:            2,
				Labels:          nil,
			},
		},
	}

	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	introJSCode := GenerateIntroJSCodeForWorkflow(&workflow)

	compareString := `var intro = introJs();
    intro.setOptions({
        steps:
        [{"intro":"Description of step 1","element":"#some-element","position":"right","step":1,"tooltipClass":"next:\u003e previous:\u003c"},{"intro":"Description of step 2","element":"#another-element","position":"bottom","step":2,"tooltipClass":""}]
    });
    intro.start();`

	if introJSCode != compareString {
		t.Errorf("Expected: %s, got: %s", compareString, introJSCode)
	}
}
