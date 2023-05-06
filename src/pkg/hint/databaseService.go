package hint

import "errors"

// Returns all hints
// An error with an error message is returned in case something went wrong
func GetAllHints() ([]Hint, error) {
	return nil, errors.New("Not implemented yet")
}

// Returns hint with a given hint id
// An error with an error message is returned in case something went wrong
func GetHintById(HintId HintId) (Hint, error) {
	return Hint{}, errors.New("Not implemented yet")
}

// Returns a hint with a given url in the given languge
// An error with an error message is returned in case something went wrong
func GetHintForPage(language string, url string) (Hint, error) {
	return Hint{}, errors.New("Not implemented yet")
}

// Returns a hint with the given start element
// An error with an error message is returned in case something went wrong
func GetHintByStartElement(startElement string, language string, url string) (Hint, error) {
	return Hint{}, errors.New("Not implemented yet")
}

// Creates a hint with the given json information
// An error with an error message is returned in case something went wrong
func CreateHint(hintContent string) (Hint, error) {
	return Hint{}, errors.New("Not implemented yet")
}

// Overwrites an already existing hint with the given json information or creates a new one if
// the hint does not exist already
// An error with an error message is returned in case something went wrong
func OverwriteHint(hintContent string) (Hint, error) {
	return Hint{}, errors.New("Not implemented yet")
}

// Deletes a hint with the given start element and url
// An error with an error message is returned in case something went wrong
func DeleteHintByStartElement(startElement string, url string) error {
	return errors.New("Not implemented yet")
}
