package utils

import (
	"encoding/json"
	"fmt"
	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs/introJS"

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

	// Encode the intro.js steps as JSON
	stepsJSON, _ := json.Marshal(introJSHints)

	// Generate the JavaScript code for intro.js
	jsCode := fmt.Sprintf(`var intro = introJs();
    intro.setOptions({
        hints:
        %s
    });
    intro.addHints();`, string(stepsJSON))

	return jsCode
}
