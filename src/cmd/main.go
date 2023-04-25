package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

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

	mainDir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	if err != nil {
		panic(err)
	}
	// Create a relative path from the main file to the file
	jsonFilePath := filepath.Join(mainDir, "../tests/workflows/patient-documents-hints.json")

	jsonBytes, err := ioutil.ReadFile(jsonFilePath)
	if err != nil {
		panic(err)
	}
	jsonString := string(jsonBytes)
	hint := utils.GenerateHintFromJson(jsonString)
	// hint := createTestHint()
	hintJSCode := utils.GenerateIntroJSCodeForHint(&hint, "en")
	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	// workflow := createTestWorkflow()
	// introJSCode := utils.GenerateIntroJSCodeForWorkflow(&workflow, "de")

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
				Title: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Description: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Position: BottomLeft,
				Step:     1,
			},
			{
				PageLocation:    "/path/to/page2",
				ElementSelector: "#test2",
				Title: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Description: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Position: BottomLeft,
				Step:     2,
			},
			{
				PageLocation:    "/path/to/page2",
				ElementSelector: "#test3",
				Title: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Description: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Position: TopLeft,
				Step:     3,
			},
		},
	}
	return hint
}

func createTestWorkflow() Workflow {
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
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Description: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Position: Right,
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
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Description: map[string]string{
					"en": "English",
					"it": "Italian",
					"de": "German",
				},
				Position: Bottom,
				Step:     2,
				Labels:   nil,
			},
		},
	}
	return workflow
}
