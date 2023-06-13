package hint

type IntroJSHint struct {
	StartElement string               `json:"start-element"`
	HintElements []IntroJSHintElement `json:"hint-elements"`
}
