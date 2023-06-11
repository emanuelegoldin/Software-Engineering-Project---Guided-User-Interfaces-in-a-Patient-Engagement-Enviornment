package hint

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
)

const (
	hintTemplate = `<script>
    var intro = introJs();
    intro.setOptions({
        hints: [{{range .}}
            {
                "hint": "{{.Hint}}",
                "element": "{{.Element}}",
                "hintPosition": "{{.Position}}"
            },{{end}}
        ]
    });
    intro.addHints();
</script>
`
)

func GenerateHintFromJson(content string) Hint {
	var hint Hint
	err := json.Unmarshal([]byte(content), &hint)
	if err != nil {
		panic(err)
	}
	return hint
}

func (h Hint) GenerateIntroJSCode(languageCode string) (string, error) {

	introJSHints, err := GenerateIntroJsHints(&h, languageCode)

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
	tmpl, err := template.New("introJSHints").Parse(hintTemplate)
	if err != nil {
		panic(err)
	}
	return tmpl, err
}

// GenerateIntroJsHints TODO: check if it makes sense to export this function or rework tests
func GenerateIntroJsHints(Hint *Hint, languageCode string) ([]IntroJSHint, error) {

	if Hint == nil {
		return nil, errors.New("the hint is nil")
	}

	if len(Hint.Hints) == 0 {
		return nil, errors.New("no hint in list")
	}

	if Hint.HintId.PageLocation == "" {
		return nil, errors.New("the page location of the hint should not be null")
	}
	// Create a slice to hold the intro.js steps
	var introJSHints []IntroJSHint

	// Convert each workflow step to an intro.js step
	for _, hint := range Hint.Hints {

		err := validateHint(&hint)
		if err != nil {
			return nil, err
		}

		introJSHint := IntroJSHint{
			Element:  hint.ElementSelector,
			Position: hint.Position,
			Hint:     hint.Description[languageCode],
		}
		introJSHints = append(introJSHints, introJSHint)
	}
	return introJSHints, nil
}

func validateHint(HintElement *HintElement) error {
	if HintElement.Title == nil {
		return errors.New("the map of titles of the hint should not be null")
	}
	if HintElement.ElementSelector == "" {
		return errors.New("the element selector of the hint should not be null")
	}
	return nil
}
