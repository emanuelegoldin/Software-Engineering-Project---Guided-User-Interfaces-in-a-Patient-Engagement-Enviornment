package hint

// IntroJSStep is a struct that represents a step in the IntroJS javascript code that will be generated.
type IntroJSHint struct {
	Hint     string       `json:"hint"`
	Title    string       `json:"title"`
	Element  string       `json:"element"`
	Position HintPosition `json:"hintPosition"`
}
