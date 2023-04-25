package main

import (
	"context"
	"fmt"

	mongodb "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/database"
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

	hint := createTestHint()
	hintJSCode := utils.GenerateIntroJSCodeForHint(&hint)
	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	// workflow := createTestWorkflow()
	// introJSCode := utils.GenerateIntroJSCodeForWorkflow(&workflow)

	// print the intro.js code
	fmt.Println(hintJSCode)

	// test db connection
	c := mongodb.NewClient()
	if err := c.Connect(); err != nil {
		panic(fmt.Sprintf("Connection failed: %v\n", err))
	}
	fmt.Println("Connected to MongoDB")
	err := c.Ping(context.TODO(), nil)
	if err != nil {
		panic(fmt.Sprintf("Ping failed: %v\n", err))
	}
	fmt.Println("Ping successful")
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
