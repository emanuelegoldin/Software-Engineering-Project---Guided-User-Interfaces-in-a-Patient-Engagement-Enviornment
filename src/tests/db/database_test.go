/*	TODO: create expected intermidiate results;
*	test edge cases:
*		- Update non-existent field in an existing document
*		- Update non-existent document
*		- Update with invalid value
*		- Store invalid document
 */
package database_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	. "src/internal/databaseMongo"
	db "src/pkg/db"
	"src/pkg/hint"
	"src/pkg/workflow"

	"github.com/google/go-cmp/cmp"
)

const (
	workflowPageLocation = "/group/patient-portal/health-record"
	workflowStartElement = "guidanceStart"
	hintPageLocation     = "location"
	hintStartElement     = "start-element"

	expected = "./dummies/expected"
)

var expectedResPath func(string, string) string = func(entity, lang string) string {
	return fmt.Sprintf("%s/%s-%s.json", expected, entity, lang)
}

var c db.DB = NewClient()

func TestSuiteDbInteractions(t *testing.T) {

	// Init
	c.Connect()
	// Store dummy data
	w, _ := workflow.FromFile("./dummies/storedWorkflow.json")
	h, _ := hint.FromFile("./dummies/storedHint.json")
	c.CreateWorkflow(w)
	c.CreateHint(h)

	// Tests
	t.Run("Get existing workflow", testReadExistingWorkflowFromDb)
	t.Run("Get existing hints", testReadExistingHintsFromDb)
	t.Run("Store valid workflow", testStoreValidWorkflowIntoDb)
	t.Run("Store valid hints", testStoreValidHintsIntoDb)
	t.Run("Store document with already existing id", testStoreAlreadyExistingDocumentShouldError)
	t.Run("Try to get a non-existing workflow", testReadNotExistingWorkflowFromDb)

	// Clean up
	c.DeleteWorkflow(w.WorkflowId)
	c.DeleteHint(h.HintId)
	c.CloseConnection()
}

func testReadExistingWorkflowFromDb(t *testing.T) {
	en, _ := workflow.FromFile(expectedResPath("workflow", "en"))
	it, _ := workflow.FromFile(expectedResPath("workflow", "it"))

	testCases := []struct {
		id       workflow.WorkflowId
		language string
		want     workflow.Workflow
	}{
		{
			id: workflow.WorkflowId{
				PageLocation:      workflowPageLocation,
				StartElementClick: workflowStartElement,
			},
			language: "en",
			want:     en,
		},
		{
			id: workflow.WorkflowId{
				PageLocation:      workflowPageLocation,
				StartElementClick: workflowStartElement,
			},
			language: "it",
			want:     it,
		},
	}
	for _, tc := range testCases {
		got, err := c.GetWorkflowByIdAndLanguage(tc.id, tc.language)
		if err != nil {
			t.Fatalf("LoadWorkflow failed: %+v", err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testReadNotExistingWorkflowFromDb(t *testing.T) {
	id := workflow.WorkflowId{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetWorkflowById(id)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("LoadWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testReadExistingHintsFromDb(t *testing.T) {
	en, _ := hint.FromFile(expectedResPath("hint", "en"))
	it, _ := hint.FromFile(expectedResPath("hint", "it"))

	testCases := []struct {
		id       hint.HintId
		language string
		want     hint.Hint
	}{
		{
			id: hint.HintId{
				PageLocation:      hintPageLocation,
				StartElementClick: hintStartElement,
			},
			language: "en",
			want:     en,
		},
		{
			id: hint.HintId{
				PageLocation:      hintPageLocation,
				StartElementClick: hintStartElement,
			},
			language: "it",
			want:     it,
		},
	}
	for _, tc := range testCases {
		got, err := c.GetHintByIdAndLanguage(tc.id, tc.language)
		if err != nil {
			t.Fatalf("LoadHintsByPage failed: %+v", err)

		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testReadNotExistingHintsFromDb(t *testing.T) {
	id := hint.HintId{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetHintById(id)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("LoadWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testStoreValidWorkflowIntoDb(t *testing.T) {
	w, err := workflow.FromFile("../../tests/workflows/physician-overview-search-criteria.json")
	if err != nil {
		t.Fatalf("workflow.FromFile failed: %+v", err)
	}
	err = c.CreateWorkflow(w)
	if err != nil {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
	c.DeleteWorkflow(w.WorkflowId)
}

func testStoreValidHintsIntoDb(t *testing.T) {
	h, err := hint.FromFile("../../tests/hints/physician-laboratory-hints.json")
	if err != nil {
		t.Fatalf("FromFile failed: %+v", err)
	}
	err = c.CreateHint(h)
	if err != nil {
		t.Fatalf("StoreHints failed: %+v", err)
	}
	c.DeleteHint(h.HintId)
}

func testStoreAlreadyExistingDocumentShouldError(t *testing.T) {
	w, _ := workflow.FromFile("../../tests/workflows/physician-overview-search-criteria.json")
	h, _ := hint.FromFile("../../tests/hints/physician-laboratory-hints.json")

	c.CreateWorkflow(w)
	c.CreateHint(h)
	err := c.CreateWorkflow(w)
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
	err = c.CreateHint(h)
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
	c.DeleteWorkflow(w.WorkflowId)
	c.DeleteHint(h.HintId)
}
