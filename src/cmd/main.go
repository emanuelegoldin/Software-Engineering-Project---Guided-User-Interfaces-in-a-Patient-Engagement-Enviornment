package main

import (
	"fmt"

	Hint "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/hint"
	Workflow "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/workflow"
)

func main() {
	// generate intro.js code for the workflow
	fmt.Println("*********** WORKFLOW ***********")
	workflow, err := Workflow.FromFile("../tests/workflows/physician-overview-search-criteria.json")
	if err != nil {
		panic(err)
	}
	introJSCode, err := workflow.GenerateIntroJSCode("en")
	if err != nil {
		panic(err)
	}
	fmt.Println(introJSCode)

	// generate intro.js code for the hint
	fmt.Println("*********** HINT ***********")
	hint := Hint.FromFile("../tests/hints/physician-laboratory-hints.json")
	introJSHint, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if err != nil {
		panic(err)
	}
	fmt.Println(introJSHint)

}
