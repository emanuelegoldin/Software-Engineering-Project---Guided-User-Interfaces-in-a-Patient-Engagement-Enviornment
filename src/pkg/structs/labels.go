package structs

// Labels is a struct that contains the labels for the buttons in the guided UI.
type Labels struct {
	NextLabel string `json:"next"`
	PrevLabel string `json:"prev"`
	DoneLabel string `json:"done"`
}
