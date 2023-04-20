package main

import (
	"fmt"

	. "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/utils"
)

type Workflow = structs.Workflow

type Step = structs.Step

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
	introJSCode := utils.GenerateIntroJSCodeForWorkflow(&workflow)

	// print the intro.js code
	fmt.Println(introJSCode)
}
