package workflow

// Step is a struct that represents a step from our custom workflows. These steps will later be converted to
// IntroJS steps using the IntroJSStep struct.
type Step struct {
	OnChange        string            `json:"on-change"`
	ElementSelector string            `json:"element-selector"`
	Title           map[string]string `json:"title"`
	Description     map[string]string `json:"description"`
	Position        TooltipPosition   `json:"position"`
	Step            int               `json:"step"`
}
