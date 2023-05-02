package tests

import (
	"os"
	"path"
	"strings"
	"testing"

	workflow2 "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/workflow"
)

func firstDifference(s1, s2 string) int {
	minLength := len(s1)
	if len(s2) < minLength {
		minLength = len(s2)
	}

	for i := 0; i < minLength; i++ {
		if s1[i] != s2[i] {
			return i
		}
	}

	if len(s1) != len(s2) {
		return minLength
	}

	return -1
}

func TestJavaScriptGeneration(t *testing.T) {
	wd, _ := os.Getwd()
	workflow := workflow2.FromFile(path.Join(wd, "workflows/physician-overview-search-criteria.json"))
	// Do something with the CustomWorkflow variable
	// generate intro.js code for the workflow
	introJSCode := strings.TrimSpace(workflow.GenerateIntroJSCode("en"))

	comparisonBytes, err := os.ReadFile("GeneratedIntroJS/physician-overview-search-criteria.html")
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
