package main

import (
	"fmt"
	. "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/enums"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
	Workflow "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/workflow"
)

type Step = Workflow.Step
type Hint = structs.Hint
type HintElement = structs.HintElement

func main() {
	// Create a test workflow

	//mainDir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	//if err != nil {
	//	panic(err)
	//}
	// Create a relative path from the main file to the file

	//hint := utils.GenerateHintFromJson(jsonString)
	////hint := createTestHint()
	//hintJSCode := utils.GenerateIntroJSCodeForHint(&hint, "en")
	// Do something with the Workflow variable
	// generate intro.js code for the workflow
	workflow := Workflow.FromFile("src/tests/workflows/physician-overview-search-criteria.json")
	introJSCode := workflow.GenerateIntroJSCode("en")

	// print the intro.js code
	fmt.Println(introJSCode)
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

func createTestWorkflow() Workflow.Workflow {
	workflow := Workflow.Workflow{
		Name: "Some Workflow",
		Description: map[string]string{
			"en": "English",
			"it": "Italian",
			"de": "German",
		},
		Labels: structs.Labels{
			NextLabel: "Next",
			PrevLabel: "Previous",
			DoneLabel: "Done",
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
			},
		},
	}
	return workflow
}
