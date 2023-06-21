package hint

import "html/template"

type IntroJSHintElement struct {
	Hint     template.HTML `json:"hint"`
	Title    string        `json:"title"`
	Element  template.HTML `json:"element"`
	Position HintPosition  `json:"hintPosition"`
}
