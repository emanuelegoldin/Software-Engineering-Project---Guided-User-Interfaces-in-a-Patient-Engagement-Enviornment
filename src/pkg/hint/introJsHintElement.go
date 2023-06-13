package hint

type IntroJSHintElement struct {
	Hint     string       `json:"hint"`
	Title    string       `json:"title"`
	Element  string       `json:"element"`
	Position HintPosition `json:"hintPosition"`
}
