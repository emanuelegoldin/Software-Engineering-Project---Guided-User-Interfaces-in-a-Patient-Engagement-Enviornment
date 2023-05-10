package workflow

// Step is a struct that represents a step from our custom workflows. These steps will later be converted to
// IntroJS steps using the IntroJSStep struct.
type Step struct {
	OnChange        string            `json:"on-change" bson:"onChange,omitempty"`
	ElementSelector string            `json:"element-selector" bson:"elementSelector,omitempty"`
	Title           map[string]string `json:"title" bson:"title,omitempty"`
	Description     map[string]string `json:"description" bson:"description,omitempty"`
	Position        TooltipPosition   `json:"position" bson:"position,omitempty"`
	Step            int               `json:"step" bson:"step,omitempty"`
}
