/*
Tests to cover:

*/

package tests

import (
	"os"
	"path"
	"strings"
	"testing"

	Hint "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/hint"
)

func TestJavaScriptGenerationForHint(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/physician-laboratory-hints.json"))
	// Do something with the CustomWorkflow variable
	// generate intro.js code for the workflow
	introJSCode := strings.TrimSpace(Hint.GenerateIntroJSCodeForHint(&hint, "en"))

	comparisonBytes, err := os.ReadFile("GeneratedIntroJS/physician-laboratory-hints.html")
	if err != nil {
		panic(err)
	}

	// load comparison from file
	compareString := strings.TrimSpace(string(comparisonBytes))

	if strings.Compare(compareString, introJSCode) != 0 {
		t.Errorf("Expected\n%s\n --- \ngot\n%s", compareString, introJSCode)
		t.Errorf("First difference at index %d, which are characters %s and %s.", firstDifference(compareString, introJSCode), string(compareString[firstDifference(compareString, introJSCode)]), string(introJSCode[firstDifference(compareString, introJSCode)]))
	}
}
