package utils

import (
	"testing"

	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
)

type Workflow = structs.Workflow

type Step = structs.Step

func TestJavaScriptGeneration(t *testing.T) {
	// Create a test workflow
	workflow := Workflow{
		Name: "Some Workflow",
		Description: map[string]string{
			"en": "English",
			"it": "Italian",
			"de": "German",
		},
		Steps: []Step{
			{
				OnChange:        "some onchange event",
				ElementSelector: "#some-element",
				Title: map[string]string{
					"en": "This field denotes a group of documents.",
					"it": "Questo campo indica un gruppo di documenti.",
				},
				Description: map[string]string{
					"en": "This field denotes a group of documents.",
					"it": "Questo campo indica un gruppo di documenti.",
				},
				Position: enums.Right,
				Step:     1,
				Labels: map[string]string{
					"next":     ">",
					"previous": "<",
				},
			},
			{
				OnChange:        "some other onchange event",
				ElementSelector: "#another-element",
				Title: map[string]string{
					"en": "This field denotes a group of documents.",
					"it": "Questo campo indica un gruppo di documenti.",
				},
				Description: map[string]string{
					"en": "This field denotes a group of documents.",
					"it": "Questo campo indica un gruppo di documenti.",
				},
				Position: enums.Bottom,
				Step:     2,
				Labels:   nil,
			},
		},
	}

	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	introJSCode := GenerateIntroJSCodeForWorkflow(&workflow, "en")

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
