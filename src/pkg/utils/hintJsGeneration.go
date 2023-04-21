package utils

import (
	"encoding/json"
	"fmt"

	"git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/structs"
)

func GenerateIntroJSCodeForHint(Hint *structs.Hint) string {

	// Create a slice to hold the intro.js steps
	var introJSHints []structs.IntroJSHint

	// Convert each workflow step to an intro.js step
	for _, hint := range Hint.Hints {
		introJSHint := structs.IntroJSHint{
			Element:  hint.ElementSelector,
			Position: hint.Position,
			Hint:     hint.Description,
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
