package hint

import (
	"bytes"
	"encoding/json"
	"html/template"
)

func GenerateHintFromJson(content string) Hint {
	var hint Hint
	err := json.Unmarshal([]byte(content), &hint)
	if err != nil {
		panic(err)
	}
	return hint
}

func GenerateIntroJSCodeForHint(Hint *Hint, languageCode string) string {

	introJSHints := generateIntroJsHints(Hint, languageCode)

	// Generate the JavaScript code for intro.js
	tmpl, _ := loadIntroJSGenerationHintTemplate()

	jsCode := executeIntroJSHintTemplate(tmpl, introJSHints)

	return jsCode.String()
}

func executeIntroJSHintTemplate(tmpl *template.Template, introJSHints []IntroJSHint) bytes.Buffer {
	var jsCode bytes.Buffer
	err := tmpl.Execute(&jsCode, introJSHints)
	if err != nil {
		panic(err)
	}
	return jsCode
}

func loadIntroJSGenerationHintTemplate() (*template.Template, error) {
	// TODO: Make this path relative to the main.go file
	tmpl, err := template.ParseFiles("../resources/templates/introjs-hint.tmpl")
	if err != nil {
		panic(err)
	}
	return tmpl, err
}

func generateIntroJsHints(Hint *Hint, languageCode string) []IntroJSHint {
	// Create a slice to hold the intro.js steps
	var introJSHints []IntroJSHint

	// Convert each workflow step to an intro.js step
	for _, hint := range Hint.Hints {
		introJSHint := IntroJSHint{
			Element:  hint.ElementSelector,
			Position: hint.Position,
			Hint:     hint.Description[languageCode],
		}

		introJSHints = append(introJSHints, introJSHint)
	}
	return introJSHints
}
