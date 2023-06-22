package hint

/*
When copying the JS code while debugging this file, an exception will be thrown:
"Document is not focused"
The reason for this is the following:
This error happens in Chrome when there is delay in writing to clipboard and user is not focusing on the window.
(see https://medium.com/nerd-for-tech/navigator-clipboard-api-b96be187df5d for reference)
A possible workaround would be to set a timer (contra productive if the user is not debugging)
*/
import (
	"bytes"
	"errors"
	"text/template"
)

const (
	hintTemplate = `
	  document.addEventListener('DOMContentLoaded', function() {
      var startElement = document.getElementById("{{.StartElement}}");
      startElement.addEventListener('click', function() {
        showIntro();
      });

      function showIntro() {
		var intro = introJs();
		intro.setOptions({
			hints: [{{range .HintElements}}
				{
					"hint": "<h1 class='introjs-tooltip-title'>{{.Title}}</h1>{{.Hint}}",
					"element": "{{jsEscape  .Element}}",
					"hintPosition": "{{.Position}}"
				},{{end}}
			]
		});
			intro.setOption("hintButtonLabel", "✓");
			intro.addHints();
		  }
		});
	`
)

func executeIntroJSTemplate(tmpl *template.Template, introJsHint IntroJSHint) (bytes.Buffer, error) {
	var jsCode bytes.Buffer
	err := tmpl.Execute(&jsCode, introJsHint)

	return jsCode, err
}

func loadIntroJSGenerationTemplate() (*template.Template, error) {

	tmpl, err := template.New("introJSHint").Funcs(template.FuncMap{
		"jsEscape": func(s string) string {
			return template.JSEscapeString(s)
		},
	}).Parse(hintTemplate)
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
	for _, hintElement := range hint.Hints {
		introJSHintElement := IntroJSHintElement{
			Element:  hintElement.ElementSelector,
			Position: hintElement.Position,
			Hint:     hintElement.Description[languageCode],
			Title:    hintElement.Title[languageCode],
		}
		introJSHintElements = append(introJSHintElements, introJSHintElement)
	}
	return introJSHintElements, nil
}
