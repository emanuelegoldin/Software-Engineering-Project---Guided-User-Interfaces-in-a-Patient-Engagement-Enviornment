package hint

import (
	"bytes"
	"encoding/json"
	"errors"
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

func GenerateIntroJSCodeForHint(Hint *Hint, languageCode string) (string, error) {

	introJSHints, err := generateIntroJsHints(Hint, languageCode)

	if err == nil {
		// Generate the JavaScript code for intro.js
		tmpl, _ := loadIntroJSGenerationHintTemplate()

		jsCode := executeIntroJSHintTemplate(tmpl, introJSHints)

		return jsCode.String(), nil
	}
	return "", err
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

func generateIntroJsHints(Hint *Hint, languageCode string) ([]IntroJSHint, error) {

	if Hint == nil {
		return nil, errors.New("the hint is nil")
	}

	if len(Hint.Hints) == 0 {
		return nil, errors.New("no hint in list")
	}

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
	return introJSHints, nil
}
