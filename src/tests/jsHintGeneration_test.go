/*
Tests to cover:
- is amount of hints okay
- is id as expected
- check first hint: is id, element and position correct?
- warning if hint is not valid (todo implementation)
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
	hint := Hint.FromFile(path.Join(wd, "hints/patient-documents-hints.json"))

	introJsCode, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if err != nil {
		t.Errorf("An unexpected error occurred: %s", err.Error())
	}
	introJSCode := strings.TrimSpace(introJsCode)
	comparisonBytes, err := os.ReadFile("GeneratedIntroJS/patient-documents-hints.html")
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

func TestIfJavaScriptGeneratedCodeIsScript(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/patient-documents-hints.json"))

	introJsCode, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if err != nil {
		t.Errorf("An unexpected error occurred: %s", err.Error())
	}
	introJSCode := strings.TrimSpace(introJsCode)

	if !strings.HasPrefix(introJSCode, "<script>") && !strings.HasSuffix(introJSCode, "</script>") {
		t.Errorf("Generated code is not a script: %s", introJSCode)
	}
}

func TestJavaScriptGeneratedCodeNilHint(t *testing.T) {
	introJsCode, err := Hint.GenerateIntroJSCodeForHint(nil, "en")
	if introJsCode != "" {
		t.Errorf("nil not handled properly")
	}
	expectedError := "the hint is nil"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForEmptyHintList(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/empty-hint.json"))

	introJsCode, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if introJsCode != "" {
		t.Errorf("empty hint list not handled properly")
	}
	expectedError := "no hint in list"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForEmptyPageLocation(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/empty-page-location.json"))

	introJsCode, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if introJsCode != "" {
		t.Errorf("empty page location not handled properly")
	}
	expectedError := "the page location of the hint should not be null"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForEmptyTitle(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/empty-titles.json"))

	introJsCode, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if introJsCode != "" {
		t.Errorf("empty titles not handled properly")
	}
	expectedError := "the map of titles of the hint should not be null"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForEmptyElementSelector(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/empty-element-selector.json"))

	introJsCode, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if introJsCode != "" {
		t.Errorf("empty element selector not handled properly")
	}
	expectedError := "the element selector of the hint should not be null"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForHintWithInvalidLanguage(t *testing.T) {
	wd, _ := os.Getwd()
	hint := Hint.FromFile(path.Join(wd, "hints/invalid-language-code.json"))

	introJsCode, _ := Hint.GenerateIntroJSCodeForHint(&hint, "someInvalidLanguageCodee")
	if introJsCode == "" {
		t.Errorf("invalid language code not handled properly")
	}
}
