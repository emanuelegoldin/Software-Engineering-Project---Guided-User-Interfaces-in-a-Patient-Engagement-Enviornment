package hint

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
)

const (
	hintTemplate = `
	<script>
	  document.addEventListener('DOMContentLoaded', function() {
      var startElement = document.getElementById({{.StartElement}});
      startElement.addEventListener('click', function() {
        showIntro();
      });

      function showIntro() {
		var intro = introJs();
		intro.setOptions({
			hints: [{{range .HintElements}}
				{
					"hint": "{{.Hint}}",
					"element": "{{.Element}}",
					"hintPosition": "{{.Position}}"
				},{{end}}
			]
		});
			intro.addHints();
		  }
		});
	</script>
	`
)

func executeIntroJSTemplate(tmpl *template.Template, introJsHint IntroJSHint) (bytes.Buffer, error) {
	var jsCode bytes.Buffer
	err := tmpl.Execute(&jsCode, introJsHint)

	return jsCode, err
}

func loadIntroJSGenerationTemplate() (*template.Template, error) {

	tmpl, err := template.New("introJSHint").Parse(hintTemplate)
	if err != nil {
		panic(err)
	}
	return tmpl, err
}

func generateInternalIntroJSHintRepresentation(hint *Hint, introJSHintElements []IntroJSHintElement) IntroJSHint {
	introJsHint := IntroJSHint{
		HintElements: introJSHintElements,
		StartElement: hint.HintId.StartElementClick,
	}
	return introJsHint
}

func getIntroJSHintElementsFromHint(hint *Hint, languageCode string) ([]IntroJSHintElement, error) {
	// Create a slice to hold the intro.js hintElements
	var introJSHintElements []IntroJSHintElement

	if hint == nil {
		return introJSHintElements, errors.New("the hint is nil")
	}

	if len(hint.Hints) == 0 {
		return introJSHintElements, errors.New("no hintElements in given hint")
	}
	fmt.Print("*************************************HINT**********************\n", hint.Hints)
	for _, hintElement := range hint.Hints {
		introJSHintElement := IntroJSHintElement{
			Element:  hintElement.ElementSelector,
			Position: hintElement.Position,
			Hint:     hintElement.Description[languageCode],
		}
		introJSHintElements = append(introJSHintElements, introJSHintElement)
	}
	return introJSHintElements, nil
}
