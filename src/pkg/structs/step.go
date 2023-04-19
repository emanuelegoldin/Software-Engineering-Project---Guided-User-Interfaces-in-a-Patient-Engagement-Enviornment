package structs

import (
	"fmt"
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
