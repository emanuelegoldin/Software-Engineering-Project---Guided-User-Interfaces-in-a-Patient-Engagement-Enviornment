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

	Hint "src/pkg/hint"
)

func TestJavaScriptGenerationForHint(t *testing.T) {
	wd, _ := os.Getwd()
	hint, _ := Hint.FromFile(path.Join(wd, "hints/physician-laboratory-hints.json"))

	introJsCode, err := hint.GenerateIntroJSCode("en")
	if err != nil {
		t.Errorf("An unexpected error occurred: %s", err.Error())
	}
	introJSCode := strings.TrimSpace(introJsCode)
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

func TestIfJavaScriptGeneratedCodeDoesNotHaveScriptTags(t *testing.T) {
	wd, _ := os.Getwd()
	hint, _ := Hint.FromFile(path.Join(wd, "hints/physician-laboratory-hints.json"))

	introJsCode, err := hint.GenerateIntroJSCode("en")
	if err != nil {
		t.Errorf("An unexpected error occurred: %s", err.Error())
	}
	introJSCode := strings.TrimSpace(introJsCode)

	if strings.HasPrefix(introJSCode, "<script>") && strings.HasSuffix(introJSCode, "</script>") {
		t.Errorf("Generated code should not have script tags: %s", introJSCode)
	}
}

func TestJavaScriptGeneratedCodeForEmptyHintList(t *testing.T) {
	wd, _ := os.Getwd()
	hint, _ := Hint.FromFile(path.Join(wd, "hints/empty-hint.json"))

	introJsCode, err := hint.GenerateIntroJSCode("en")
	if introJsCode != "" {
		t.Errorf("empty hint list not handled properly")
	}
	expectedError := "no hintElements in given hint"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForEmptyPageLocation(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Hint.FromFile(path.Join(wd, "hints/empty-page-location.json"))

	expectedError := "missing information in fields '[id.pageLocation itemType]'"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForMalformedInput(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Hint.FromFile(path.Join(wd, "hints/malicious-input.json"))

	expectedError := "error parsing hint: json: unknown field \"step\""
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForMissingName(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Hint.FromFile(path.Join(wd, "hints/invalid-hint.json"))

	expectedError := "missing information in fields '[name for the hints is missing]'"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}
}

func TestJavaScriptGeneratedCodeForEmptyElementSelector(t *testing.T) {
	wd, _ := os.Getwd()
	_, err := Hint.FromFile(path.Join(wd, "hints/empty-element-selector.json"))

	expectedError := "missing information in fields '[itemType hint[0].elementSelector]'"
	if err.Error() != expectedError {
		t.Error("incorrect error message.\nExpected:\n", expectedError, "\ngot:\n", err.Error())
	}

}

func TestJavaScriptGeneratedCodeForHintWithInvalidLanguage(t *testing.T) {
	wd, _ := os.Getwd()
	hint, _ := Hint.FromFile(path.Join(wd, "hints/invalid-language-code.json"))

	introJsCode, _ := hint.GenerateIntroJSCode("someInvalidLanguageCodee")
	if introJsCode == "" {
		t.Errorf("invalid language code not handled properly")
	}
}
