package tests

import (
	"os"
	"path"
	"strings"
	"testing"

	Workflow "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/workflow"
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
	workflow, err := Workflow.FromFile(path.Join(wd, "workflows/physician-overview-search-criteria.json"))

	if err != nil {
		t.Errorf("Error while parsing json: %s", err)
		panic(err)
	}

	// Do something with the CustomWorkflow variable
	// generate intro.js code for the workflow
	introJSCode, err := workflow.GenerateIntroJSCode("en")
	if err != nil {
		t.Errorf("Error while generating code: %s", err)
	}

	comparisonBytes, err := os.ReadFile("GeneratedIntroJS/physician-overview-search-criteria.html")
	if err != nil {
		t.Errorf("Error while reading comparison file: %s", err)
	}

	introJSCode = strings.TrimSpace(introJSCode)
	// load comparison from file
	compareString := strings.TrimSpace(string(comparisonBytes))

	if strings.Compare(compareString, introJSCode) != 0 {
		t.Errorf("Expected\n%s\n --- \ngot\n%s", compareString, introJSCode)
		t.Errorf("First difference at index %d, which are characters %s and %s.", firstDifference(compareString, introJSCode), string(compareString[firstDifference(compareString, introJSCode)]), string(introJSCode[firstDifference(compareString, introJSCode)]))
	}
}

func TestIfJavaScriptGeneratedWorkflowIsReturningWithScriptTags(t *testing.T) {
	wd, _ := os.Getwd()
	workflow, err := Workflow.FromFile(path.Join(wd, "workflows/physician-overview-search-criteria.json"))

	if err != nil {
		t.Errorf("Error while parsing json: %s", err)
	}

	introJSCode, err := workflow.GenerateIntroJSCode("en")

	if err != nil {
		t.Errorf("Error while generating code: %s", err)
	}

	introJSCode = strings.TrimSpace(introJSCode)

	if !strings.HasPrefix(introJSCode, "<script>") && !strings.HasSuffix(introJSCode, "</script>") {
		t.Errorf("Generated code is not a script: %s", introJSCode)
	}
}

func TestJavaScriptGeneratedCodeForEmptyWorkflowList(t *testing.T) {
	wd, _ := os.Getwd()
	workflow, err := Workflow.FromFile(path.Join(wd, "workflows/empty-steps.json"))

	if err != nil {
		t.Errorf("Error while parsing json: %s", err)
	}

	introJSCode, err := workflow.GenerateIntroJSCode("en")

	if introJSCode != "" {
		t.Errorf("empty workflow list not handled properly")
	}

	introJSCode = strings.TrimSpace(introJSCode)

	expectedError := "no steps in given workflow"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

// Malformed root element (missing id.pagelocation)
func TestJavaScriptGeneratedCodeForMalformedWorkflow(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Workflow.FromFile(path.Join(wd, "workflows/malformed-workflow-root.json"))

	expectedError := "malformed workflow: workflow is missing information in field 'id'"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

// Malformed root element (missing steps)
func TestJavaScriptGeneratedCodeForMalformedStepsWorkflow(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Workflow.FromFile(path.Join(wd, "workflows/malformed-workflow-steps.json"))

	expectedError := "malformed workflow: workflow is missing information in field 'steps'"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

// Malformed root element (additional field malicious)
func TestJavaScriptGeneratedCodeForMalformedAdditionalItemWorkflow(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Workflow.FromFile(path.Join(wd, "workflows/malformed-workflow-random-additional-item.json"))

	expectedError := "error parsing workflow: json: unknown field \"malicious\""
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

// Malformed root element (garbage input)
func TestJavaScriptGeneratedCodeForGarbageInputWorkflow(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Workflow.FromFile(path.Join(wd, "workflows/garbage-input.json"))

	println(err.Error())

	if err == nil {
		t.Error("Error expected!", err.Error())
	}
}

// Malformed root element (garbage input)
func TestJavaScriptGeneratedCodeForMissingStepTitleWorkflow(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Workflow.FromFile(path.Join(wd, "workflows/empty-titles-workflow.json"))

	expectedError := "malformed workflow: workflow is missing information in field 'title'"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}
