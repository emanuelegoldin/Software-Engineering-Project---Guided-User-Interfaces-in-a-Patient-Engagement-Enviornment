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
	"sort"
	"testing"

	. "src/internal/databaseMongo"
	db "src/pkg/db"
	"src/pkg/hint"
	"src/pkg/structs"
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

var (
	expectedLanguageResultPath func(string, string) string = func(entity, lang string) string {
		return fmt.Sprintf("%s/%s-%s.json", expected, entity, lang)
	}

	pathsToValidWorkflow = []string{
		"./dummies/storedWorkflow.json",
		"../workflows/physician-overview-search-criteria.json",
		"../workflows/patient-healthcare-provideres.json",
	}

	pathsToValidHint = []string{
		"./dummies/storedHint.json",
		"../hints/physician-laboratory-hints.json",
		"../hints/patient-documents-hints.json",
	}

	c db.DB

	validWorkflows     = []workflow.Workflow{}
	validHints         = []hint.Hint{}
	validWorkflowsInfo = []workflow.WorkflowInfo{}
	validHintsInfo     = []hint.HintInfo{}
)

func cleanUpWorkflow(id structs.Id) {
	c.DeleteWorkflow(id)
}

func cleanUpHint(id structs.Id) {
	c.DeleteHint(id)
}

func readWorkflowsFromFiles() {
	for _, path := range pathsToValidWorkflow {
		w, _ := workflow.FromFile(path)
		validWorkflows = append(validWorkflows, w)
		validWorkflowsInfo = append(validWorkflowsInfo, workflow.WorkflowInfo{Id: w.WorkflowId, Name: w.Name, Description: w.Description})
	}
}

func readHintsFromFiles() {
	for _, path := range pathsToValidHint {
		h, _ := hint.FromFile(path)
		validHints = append(validHints, h)
		validHintsInfo = append(validHintsInfo, hint.HintInfo{Id: h.HintId, Name: h.Name, Description: h.Description})
	}
}

func sortDocuments[Doc db.ReturnedStructure](documents []Doc, less func(i, j int) bool) {
	sort.SliceStable(documents, less)
}

func sortWorkflows(documents []workflow.Workflow) {
	sortDocuments[workflow.Workflow](documents, func(i, j int) bool {
		return documents[i].DBId < documents[j].DBId
	})
}

func sortWorkflowsInfo(documents []workflow.WorkflowInfo) {
	sortDocuments[workflow.WorkflowInfo](documents, func(i, j int) bool {
		return documents[i].Id.PageLocation < documents[j].Id.PageLocation
	})
}

func sortHints(documents []hint.Hint) {
	sortDocuments[hint.Hint](documents, func(i, j int) bool {
		return documents[i].DBId < documents[j].DBId
	})
}

func sortHintsInfo(documents []hint.HintInfo) {
	sortDocuments[hint.HintInfo](documents, func(i, j int) bool {
		return documents[i].Id.PageLocation < documents[j].Id.PageLocation
	})
}

func TestMain(m *testing.M) {
	// Init
	readWorkflowsFromFiles()
	sortWorkflows(validWorkflows)
	sortWorkflowsInfo(validWorkflowsInfo)
	readHintsFromFiles()
	sortHints(validHints)
	sortHintsInfo(validHintsInfo)
	// Connect to db
	c = NewClient()
	c.Connect()
	m.Run()
	c.CloseConnection()
}

func TestConnection(t *testing.T) {
	client := NewClient()
	defer client.CloseConnection()
	if err := client.Connect(); err != nil {
		t.Errorf("Connection failed: %v", err)
	}
}

func TestCloseConnection(t *testing.T) {
	client := NewClient()
	client.Connect()
	client.CloseConnection()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Closing connection failed: %v", r)
		}
	}()
}

func TestSuiteDbInteractions(t *testing.T) {

	// Init
	c.Connect()

	// Tests
	t.Run("Store valid workflow", testStoreValidWorkflowIntoDb)
	t.Run("Store valid hints", testStoreValidHintsIntoDb)
	t.Run("Get existing workflow (by id)", testGetExistingWorkflowById)
	t.Run("Get existing workflow (by id and language)", testGetExistingWorkflowByIdAndLanguageFromDb)
	t.Run("Get existing hint (by id)", testGetExistingHintById)
	t.Run("Get existing hints (by id and language)", testGetExistingHintByIdAndLanguageFromDb)
	t.Run("Store workflow with already existing id should fail", testStoreAlreadyExistingWorkflowShouldError)
	t.Run("Store hint with already existing id should fail", testStoreAlreadyExistingHintShouldError)
	t.Run("Try to get a non-existing workflow (by id)", testGetNonExistingWorkflowByIdFromDb)
	t.Run("Try to get a non-existing workflow (by id and language)", testGetNonExistingWorkflowByIdAndLanguage)
	t.Run("Try to get a non-existing hint (by id)", testGetNonExistingHintByIdFromDb)
	t.Run("Try to get a non-existing hint (by id and language)", testGetNonExistingHintByIdAndLanguage)
	t.Run("Get all workflows", testGetAllWorkflowsFromDb)
	t.Run("Get all hints", testGetAllHintsFromDb)
	t.Run("Get all workflows info", testGetAllStoredWorkflowsInfoFromDb)
	t.Run("Get all hints info", testGetAllStoredHintsInfoFromDb)
	t.Run("Update workflow", testReplaceExistingWorkflow)
	t.Run("Update hint", testReplaceExistingHint)
	t.Run("Update non-existing workflow should fail", testReplaceNonExistingWorkflowShouldError)
	t.Run("Update non-existing hint should fail", testReplaceNonExistingHintShouldError)
	t.Run("Get workflow by id and language with invalid language should fail", testGetWorkflowByIdAndInvalidLanguageShouldError)
	t.Run("Get hint by id and language with invalid language should fail", testGetHintByIdAndInvalidLanguageShouldError)
	t.Run("Delete workflows", testDeleteExistingWorkflowsFromDb)
	t.Run("Delete hints", testDeleteExistingHintsFromDb)

	t.Cleanup(func() {
		for _, workflow := range validWorkflows {
			cleanUpWorkflow(workflow.WorkflowId)
		}
		for _, hint := range validHints {
			cleanUpHint(hint.HintId)
		}
		c.CloseConnection()
	})
}

func testStoreValidWorkflowIntoDb(t *testing.T) {

	for idx, workflow := range validWorkflows {
		err := c.CreateWorkflow(workflow)
		if err != nil {
			t.Fatalf("Create workflow from file %s failed: %+v", pathsToValidWorkflow[idx], err)
		}
	}

}

func testStoreValidHintsIntoDb(t *testing.T) {
	for idx, hint := range validHints {
		err := c.CreateHint(hint)
		if err != nil {
			t.Fatalf("Create hint from file %s failed: %+v", pathsToValidHint[idx], err)
		}
	}
}

func testGetExistingWorkflowByIdAndLanguageFromDb(t *testing.T) {
	en, _ := workflow.FromFile(expectedLanguageResultPath("workflow", "en"))
	it, _ := workflow.FromFile(expectedLanguageResultPath("workflow", "it"))

	testCases := []struct {
		id       structs.Id
		language string
		want     workflow.Workflow
	}{
		{
			id: structs.Id{
				PageLocation:      workflowPageLocation,
				StartElementClick: workflowStartElement,
			},
			language: "en",
			want:     en,
		},
		{
			id: structs.Id{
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

func testGetExistingHintByIdAndLanguageFromDb(t *testing.T) {
	en, _ := hint.FromFile(expectedLanguageResultPath("hint", "en"))
	it, _ := hint.FromFile(expectedLanguageResultPath("hint", "it"))

	testCases := []struct {
		id       structs.Id
		language string
		want     hint.Hint
	}{
		{
			id: structs.Id{
				PageLocation:      hintPageLocation,
				StartElementClick: hintStartElement,
			},
			language: "en",
			want:     en,
		},
		{
			id: structs.Id{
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

func testGetNonExistingWorkflowByIdFromDb(t *testing.T) {
	id := structs.Id{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetWorkflowById(id)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("LoadWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testGetNonExistingHintByIdFromDb(t *testing.T) {
	id := structs.Id{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetHintById(id)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("LoadWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testStoreAlreadyExistingWorkflowShouldError(t *testing.T) {
	err := c.CreateWorkflow(validWorkflows[0])
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
}

func testStoreAlreadyExistingHintShouldError(t *testing.T) {
	err := c.CreateHint(validHints[0])
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
}

func testGetAllWorkflowsFromDb(t *testing.T) {
	got, err := c.GetAllWorkflows()
	if err != nil {
		t.Fatalf("GetAllWorkflows failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].DBId < got[j].DBId
	})
	if !reflect.DeepEqual(validWorkflows, got) {
		difference := cmp.Diff(validWorkflows, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetAllHintsFromDb(t *testing.T) {
	got, err := c.GetAllHints()
	if err != nil {
		t.Fatalf("GetAllHints failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].DBId < got[j].DBId
	})
	if !reflect.DeepEqual(validHints, got) {
		difference := cmp.Diff(validHints, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetAllStoredWorkflowsInfoFromDb(t *testing.T) {
	got, err := c.GetAllWorkflowsInfo()
	if err != nil {
		t.Fatalf("GetAllStoredWorkflowsInfo failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].Id.PageLocation < got[j].Id.PageLocation
	})
	if !reflect.DeepEqual(validWorkflowsInfo, got) {
		difference := cmp.Diff(validWorkflowsInfo, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetAllStoredHintsInfoFromDb(t *testing.T) {
	got, err := c.GetAllHintsInfo()
	if err != nil {
		t.Fatalf("GetAllStoredHintsInfo failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].Id.PageLocation < got[j].Id.PageLocation
	})
	if !reflect.DeepEqual(validHintsInfo, got) {
		difference := cmp.Diff(validHintsInfo, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetExistingWorkflowById(t *testing.T) {
	got, err := c.GetWorkflowById(validWorkflows[0].WorkflowId)
	if err != nil {
		t.Fatalf("GetWorkflowById failed: %+v", err)
	}
	if !reflect.DeepEqual(validWorkflows[0], got) {
		difference := cmp.Diff(validWorkflows[0], got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetNonExistingWorkflowByIdAndLanguage(t *testing.T) {
	id := structs.Id{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetWorkflowByIdAndLanguage(id, "en")
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("GetWorkflowById should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testGetExistingHintById(t *testing.T) {
	got, err := c.GetHintById(validHints[0].HintId)
	if err != nil {
		t.Fatalf("GetHintById failed: %+v", err)
	}
	if !reflect.DeepEqual(validHints[0], got) {
		difference := cmp.Diff(validHints[0], got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetNonExistingHintByIdAndLanguage(t *testing.T) {
	id := structs.Id{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetHintByIdAndLanguage(id, "en")
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("GetHintById should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testDeleteExistingWorkflowsFromDb(t *testing.T) {
	for _, workflow := range validWorkflows {
		err := c.DeleteWorkflow(workflow.WorkflowId)
		if err != nil {
			t.Fatalf("DeleteWorkflow failed: %+v", err)
		}
	}
}

func testReplaceExistingWorkflow(t *testing.T) {
	workflow := validWorkflows[0]
	workflow.Name = "new name"
	err := c.ReplaceWorkflow(workflow)
	if err != nil {
		t.Fatalf("ReplaceWorkflow failed: %+v", err)
	}
	got, _ := c.GetWorkflowById(workflow.WorkflowId)
	if !reflect.DeepEqual(workflow, got) {
		difference := cmp.Diff(workflow, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testReplaceNonExistingWorkflowShouldError(t *testing.T) {
	workflow := validWorkflows[0]
	workflow.WorkflowId.PageLocation = "not-existing"
	err := c.ReplaceWorkflow(workflow)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("ReplaceWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testReplaceExistingHint(t *testing.T) {
	hint := validHints[0]
	hint.Description = "new description"
	err := c.ReplaceHint(hint)
	if err != nil {
		t.Fatalf("ReplaceHint failed: %+v", err)
	}
	got, _ := c.GetHintById(hint.HintId)
	if !reflect.DeepEqual(hint, got) {
		difference := cmp.Diff(hint, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetWorkflowByIdAndInvalidLanguageShouldError(t *testing.T) {
	_, err := c.GetWorkflowByIdAndLanguage(validWorkflows[0].WorkflowId, "not-existing")
	if !errors.Is(err, ErrLanguageNotFound) {
		t.Fatalf("GetWorkflowByIdAndLanguage should have failed with ErrLanguageNotFound, got: %+v", err)
	}
}

func testGetHintByIdAndInvalidLanguageShouldError(t *testing.T) {
	_, err := c.GetHintByIdAndLanguage(validHints[0].HintId, "not-existing")
	if !errors.Is(err, ErrLanguageNotFound) {
		t.Fatalf("GetHintByIdAndLanguage should have failed with ErrLanguageNotFound, got: %+v", err)
	}
}

func testReplaceNonExistingHintShouldError(t *testing.T) {
	hint := validHints[0]
	hint.HintId.PageLocation = "not-existing"
	err := c.ReplaceHint(hint)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("ReplaceHint should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testDeleteExistingHintsFromDb(t *testing.T) {
	for _, hint := range validHints {
		err := c.DeleteHint(hint.HintId)
		if err != nil {
			t.Fatalf("DeleteHint failed: %+v", err)
		}
	}
}
