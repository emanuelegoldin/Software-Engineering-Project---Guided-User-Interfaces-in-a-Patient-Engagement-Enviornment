package utils

import (
	"bytes"
	"encoding/json"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs/introJS"
	"html/template"

	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
)

type Hint = structs.Hint
type HintElement = structs.HintElement

func GenerateHintFromJson(content string) structs.Hint {
	var hint Hint
	err := json.Unmarshal([]byte(content), &hint)
	if err != nil {
		panic(err)
	}
	return hint
}

func GenerateIntroJSCodeForHint(Hint *structs.Hint, languageCode string) string {

	introJSHints := generateIntroJsHints(Hint, languageCode)

	// Generate the JavaScript code for intro.js
	tmpl, _ := loadIntroJSGenerationHintTemplate()

	jsCode := executeIntroJSHintTemplate(tmpl, introJSHints)

	return jsCode.String()
}

func executeIntroJSHintTemplate(tmpl *template.Template, introJSHints []introJS.IntroJSHint) bytes.Buffer {
	var jsCode bytes.Buffer
	err := tmpl.Execute(&jsCode, introJSHints)
	if err != nil {
		panic(err)
	}
	return jsCode
}

func loadIntroJSGenerationHintTemplate() (*template.Template, error) {
	// TODO: Make this path relative to the main.go file
	tmpl, err := template.ParseFiles("src/pkg/utils/templates/introjs-hint.tmpl")
	if err != nil {
		panic(err)
	}
	return tmpl, err
}

func generateIntroJsHints(Hint *structs.Hint, languageCode string) []introJS.IntroJSHint {
	// Create a slice to hold the intro.js steps
	var introJSHints []introJS.IntroJSHint

	// Convert each workflow step to an intro.js step
	for _, hint := range Hint.Hints {
		introJSHint := introJS.IntroJSHint{
			Element:  hint.ElementSelector,
			Position: hint.Position,
			Hint:     hint.Description[languageCode],
		}

		introJSHints = append(introJSHints, introJSHint)
	}
	return introJSHints
}
