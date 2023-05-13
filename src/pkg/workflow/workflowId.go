package workflow

// WorkflowId is a struct that contains the information about the workflow id.
type WorkflowId struct {
	PageLocation      string `json:"page-location" bson:"pageLocation"`
	StartElementClick string `json:"start-element-click" bson:"startElement"`
}
