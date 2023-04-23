package main

import (
	"fmt"
	"io/ioutil"

	. "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/utils"
)

type Workflow = structs.Workflow
type Step = structs.Step
type Hint = structs.Hint
type HintElement = structs.HintElement

func main() {
	// Create a test workflow

	jsonFilePath := "/home/default/Dokumente/T1PE/guided-ui-patient-portal-1/src/tests/workflows/testhint.json"
	jsonBytes, err := ioutil.ReadFile(jsonFilePath)
	if err != nil {
		panic(err)
	}
	jsonString := string(jsonBytes)
	hint := utils.GenerateHintFromJson(jsonString)
	hintJSCode := utils.GenerateIntroJSCodeForHint(&hint)
	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	// workflow := createTestWorkflow()
	// introJSCode := utils.GenerateIntroJSCodeForWorkflow(&workflow)

	// print the intro.js code
	fmt.Println(hintJSCode)
}

func createTestHint() Hint {
	hint := Hint{
		Hints: []HintElement{
			{
				PageLocation:    "/path/to/page1",
				ElementSelector: "#test1",
				Title:           "Hint 1",
				Description:     "This is hint 1",
				Position:        BottomLeft,
				Step:            1,
			},
			{
				PageLocation:    "/path/to/page2",
				ElementSelector: "#test2",
				Title:           "Hint 2",
				Description:     "This is hint 2",
				Position:        BottomLeft,
				Step:            2,
			},
			{
				PageLocation:    "/path/to/page2",
				ElementSelector: "#test3",
				Title:           "Hint 3",
				Description:     "This is hint 3",
				Position:        TopLeft,
				Step:            3,
			},
		},
	}
	return hint
}

func createTestWorkflow() Workflow {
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
	return workflow
}
