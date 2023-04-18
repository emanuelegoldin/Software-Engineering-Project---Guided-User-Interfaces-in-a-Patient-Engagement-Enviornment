package main

import "fmt"

type Position string

const (
	Right  Position = "right"
	Left   Position = "left"
	Top    Position = "top"
	Bottom Position = "bottom"
)

type Step struct {
	OnChange        string
	ElementSelector string
	Title           string
	Description     string
	Position        Position
	Step            int
	Labels          map[string]string
}

type Workflow struct {
	Name        string
	Description string
	Steps       []Step
}

func main() {
	// Create a test workflow
	workflow := Workflow{
		Name:        "Some Workflow",
		Description: "Communication is key",
		Steps: []Step{
			{
				OnChange:        "some onchange event",
				ElementSelector: "#some-element",
				Title:           "Step 1",
				Description:     "Description of step 1",
				Position:        Right,
				Step:            1,
				Labels: map[string]string{
					"next":     ">",
					"previous": "<",
				},
			},
			{
				OnChange:        "some other onchange event",
				ElementSelector: "#another-element",
				Title:           "Step 2",
				Description:     "Description of step 2",
				Position:        Bottom,
				Step:            2,
				Labels:          nil,
			},
		},
	}

	// Do something with the Workflow variable
	fmt.Printf("Workflow name: %s\n", workflow.Name)
	fmt.Printf("Workflow description: %s\n", workflow.Description)
	fmt.Printf("Number of steps: %d\n", len(workflow.Steps))
}
