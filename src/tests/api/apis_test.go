package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"src/pkg/apis"
	"strings"
	"testing"
)

const (
	validWorkflowFile     = "../workflows/physician-overview-search-criteria.json"
	malformedWorkflowFile = "../workflows/malformed-workflow-steps.json"
	validHintFile         = "../hints/physician-laboratory-hints.json"
	malformedHintFile     = "../hints/invalid-hint.json"
	validPayload          = `{"url": "/something", "startElement": "element"}`
	malformedPayload      = `{"malformed": "/something", "malformed": "element"}`
)

func TestMain(m *testing.M) {
	// Set up
	apis.RegisterRoutes(a.Router)
	// Run tests
	m.Run()
	// Tear down
}

type App struct {
	Router *http.ServeMux
}

var a = App{
	Router: http.NewServeMux(),
}

func executeRequest(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	a.Router.ServeHTTP(rr, req)

	return rr
}

func TestMethodNotAllowed(t *testing.T) {
	req, _ := http.NewRequest("PUT", "/getAllWorkflows", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusMethodNotAllowed, response.Result().StatusCode)
	}
}

func TestGetNonExistingEndpoint(t *testing.T) {
	req, _ := http.NewRequest("GET", "/non-existing", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusNotFound, response.Result().StatusCode)
	}
}

func TestPostNonExistingEndpoint(t *testing.T) {
	req, _ := http.NewRequest("POST", "/non-existing", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusNotFound, response.Result().StatusCode)
	}
}

// Testing endpoints assuming the database is up and running
func TestSuiteWorkingDB(t *testing.T) {
	apis.RegisterDatabase(&mockDB{})
	t.Run("TestGetAllWorkflows", testGetAllWorkflows)
	t.Run("TestGetAllWorkflowsInfo", testGetAllWorkflowsInfo)
	t.Run("TestGetWorkflowById", testGetWorkflowById)
	t.Run("Get workflow by id with missing url parameter should return bad request", testGetWorkflowByIdMissingParams)
	t.Run("TestGetWorkflowByIdAndLanguage", testGetWorkflowByIdAndLanguage)
	t.Run("Get workflow by id and language with missing url parameter should return bad request", testGetWorkflowByIdAndLanguageMissingParams)
	t.Run("Create a new workflow with valid body", testCreateWorkflow)
	t.Run("Create a new workflow with malformed body should return bad request", testCreateWorkflowMalformedBody)
	t.Run("Create a new workflow with empty body should return bad request", testCreateWorkflowEmptyBody)
	t.Run("Replace an existing workflow with valid body", testReplaceWorkflow)
	t.Run("Replace an existing workflow with malformed body should return bad request", testReplaceWorkflowMalformedBody)
	t.Run("Replace an existing workflow with empty body should return bad request", testReplaceWorkflowEmptyBody)
	t.Run("Delete an existing workflow", testDeleteWorkflow)
	t.Run("Delete a workflow with malformed body should return bad request", testDeleteWorkflowMalformedBody)
	t.Run("Delete a workflow with empty body should return bad request", testDeleteWorkflowEmptyBody)
	t.Run("TestGetAllHints", testGetAllHints)
	t.Run("TestGetAllHintsInfo", testGetAllHintsInfo)
	t.Run("TestGetHintById", testGetHintById)
	t.Run("Get hint by id with missing url parameter should return bad request", testGetHintByIdMalformedUrl)
	t.Run("TestGetHintByIdAndLanguage", testGetHintByIdAndLanguage)
	t.Run("Get hint by id and language with missing url parameter should return bad request", testGetHintByIdAndLanguageMalformedUrl)
	t.Run("TestCreateHint", testCreateHint)
	t.Run("Create a new hint with malformed body should return bad request", testCreateHintMalformedBody)
	t.Run("Create a new hint with empty body should return bad request", testCreateHintEmptyBody)
	t.Run("TestReplaceHint", testReplaceHint)
	t.Run("Replace an existing hint with malformed body should return bad request", testReplaceHintMalformedBody)
	t.Run("Replace an existing hint with empty body should return bad request", testReplaceHintEmptyBody)
	t.Run("TestDeleteHint", testDeleteHint)
	t.Run("Delete a hint with malformed body should return bad request", testDeleteHintMalformedPayload)
	t.Run("Delete a hint with empty body should return bad request", testDeleteHintMalformedPayload)
	t.Run("Generating introJS code for a valid workflow should return status OK", testGenerateValidWorkflow)
	t.Run("Generating introJS code for a malformed workflow should return bad request", testGenerateMalformedWorkflow)
	t.Run("Generating introJS code for a workflow with empty body should return bad request", testGenerateEmptyWorkflow)
	t.Run("Generating introJS code for a valid hint should return status OK", testGenerateValidHint)
	t.Run("Generating introJS code for a malformed hint should return bad request", testGenerateMalformedHint)
	t.Run("Generating introJS code for a hint with empty body should return bad request", testGenerateEmptyHint)
}

// Testing endpoints assuming the database is down
func TestSuiteNotWorkingDB(t *testing.T) {
	apis.RegisterDatabase(&mockDB{ReturnError: true})
	t.Run("TestGetAllWorkflowsDBError", testGetAllWorkflowsDBError)
	t.Run("TestGetAllWorkflowsInfoDBError", testGetAllWorkflowsInfoDBError)
	t.Run("TestGetWorkflowByIdDBError", testGetWorkflowByIdDBError)
	t.Run("TestGetWorkflowByIdAndLanguageDBError", testGetWorkflowByIdAndLanguageDBError)
	t.Run("TestCreateWorkflowDBError", testCreateWorkflowDBError)
	t.Run("TestReplaceWorkflowDBError", testReplaceWorkflowDBError)
	t.Run("TestDeleteWorkflowDBError", testDeleteWorkflowDBError)
	t.Run("TestGetAllHintsDBError", testGetAllHintsDBError)
	t.Run("TestGetAllHintsInfoDBError", testGetAllHintsInfoDBError)
	t.Run("TestGetHintByIdDBError", testGetHintByIdDBError)
	t.Run("TestGetHintByIdAndLanguageDBError", testGetHintByIdAndLanguageDBError)
	t.Run("TestCreateHintDBError", testCreateHintDBError)
	t.Run("TestReplaceHintDBError", testReplaceHintDBError)
	t.Run("TestDeleteHintDBError", testDeleteHintDBError)
	t.Run("TestGenerateWorkflowDBError", testGenerateWorkflowDBError)
	t.Run("TestGenerateHintDBError", testGenerateHintDBError)
}

// Testing workflow endpoints

func testGetAllWorkflows(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllWorkflows", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetAllWorkflowsDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllWorkflows", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testGetAllWorkflowsInfo(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllWorkflowsInfo", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetAllWorkflowsInfoDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllWorkflowsInfo", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testGetWorkflowById(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getWorkflowById?url=/something&startElement=element", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetWorkflowByIdMissingParams(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getWorkflowById", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGetWorkflowByIdDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getWorkflowById?url=/something&startElement=element", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testGetWorkflowByIdAndLanguage(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getWorkflowByIdAndLanguage?url=/something&startElement=element&language=en", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetWorkflowByIdAndLanguageMissingParams(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getWorkflowByIdAndLanguage", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGetWorkflowByIdAndLanguageDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getWorkflowByIdAndLanguage?url=/something&startElement=element&language=en", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testCreateWorkflow(t *testing.T) {
	jsonData, _ := os.ReadFile(validWorkflowFile)
	req, _ := http.NewRequest("POST", "/createWorkflow", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testCreateWorkflowMalformedBody(t *testing.T) {
	jsonData, _ := os.ReadFile(malformedWorkflowFile)
	req, _ := http.NewRequest("POST", "/createWorkflow", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testCreateWorkflowEmptyBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "/createWorkflow", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testCreateWorkflowDBError(t *testing.T) {
	jsonData, _ := os.ReadFile(validWorkflowFile)
	req, _ := http.NewRequest("POST", "/createWorkflow", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testReplaceWorkflow(t *testing.T) {
	jsonData, _ := os.ReadFile(validWorkflowFile)
	req, _ := http.NewRequest("POST", "/replaceWorkflow", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testReplaceWorkflowMalformedBody(t *testing.T) {
	jsonData, _ := os.ReadFile(malformedWorkflowFile)
	req, _ := http.NewRequest("POST", "/replaceWorkflow", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testReplaceWorkflowEmptyBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "/replaceWorkflow", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testReplaceWorkflowDBError(t *testing.T) {
	jsonData, _ := os.ReadFile(validWorkflowFile)
	req, _ := http.NewRequest("POST", "/replaceWorkflow", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testDeleteWorkflow(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteWorkflow", strings.NewReader(validPayload))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testDeleteWorkflowMalformedBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteWorkflow", strings.NewReader(malformedPayload))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testDeleteWorkflowEmptyBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteWorkflow", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testDeleteWorkflowDBError(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteWorkflow", strings.NewReader(validPayload))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

// Testing hint endpoints

func testGetAllHints(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllHints", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetAllHintsDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllHints", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testGetAllHintsInfo(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllHintsInfo", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetAllHintsInfoDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getAllHintsInfo", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testGetHintById(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getHintById?url=/some/url&startElement=element", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetHintByIdMalformedUrl(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getHintById", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGetHintByIdDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getHintById?url=/some/url&startElement=element", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testGetHintByIdAndLanguage(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getHintByIdAndLanguage?url=/some/url&startElement=element&language=en", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGetHintByIdAndLanguageMalformedUrl(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getHintByIdAndLanguage", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGetHintByIdAndLanguageDBError(t *testing.T) {
	req, _ := http.NewRequest("GET", "/getHintByIdAndLanguage?url=/some/url&startElement=element&language=en", nil)

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testCreateHint(t *testing.T) {
	jsonData, _ := os.ReadFile(validHintFile)
	req, _ := http.NewRequest("POST", "/createHint", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testCreateHintMalformedBody(t *testing.T) {
	jsonData, _ := os.ReadFile(malformedHintFile)
	req, _ := http.NewRequest("POST", "/createHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testCreateHintEmptyBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "/createHint", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testCreateHintDBError(t *testing.T) {
	jsonData, _ := os.ReadFile(validHintFile)
	req, _ := http.NewRequest("POST", "/createHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testReplaceHint(t *testing.T) {
	jsonData, _ := os.ReadFile(validHintFile)
	req, _ := http.NewRequest("POST", "/replaceHint", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testReplaceHintMalformedBody(t *testing.T) {
	jsonData, _ := os.ReadFile(malformedHintFile)
	req, _ := http.NewRequest("POST", "/replaceHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testReplaceHintEmptyBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "/replaceHint", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testReplaceHintDBError(t *testing.T) {
	jsonData, _ := os.ReadFile(validHintFile)
	req, _ := http.NewRequest("POST", "/replaceHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

func testDeleteHint(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteHint", strings.NewReader(validPayload))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testDeleteHintMalformedPayload(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteHint", strings.NewReader(malformedPayload))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testDeleteHintEmptyPayload(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteHint", strings.NewReader(""))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testDeleteHintDBError(t *testing.T) {
	req, _ := http.NewRequest("POST", "/deleteHint", strings.NewReader(validPayload))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

// Testing generateJSCode endpoint for workflows

func testGenerateValidWorkflow(t *testing.T) {
	jsonData, _ := os.ReadFile(validWorkflowFile)
	req, _ := http.NewRequest("GET", "/generateWorkflow", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGenerateMalformedWorkflow(t *testing.T) {
	jsonData, _ := os.ReadFile(malformedWorkflowFile)
	req, _ := http.NewRequest("GET", "/generateWorkflow", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGenerateEmptyWorkflow(t *testing.T) {
	req, _ := http.NewRequest("GET", "/generateWorkflow", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGenerateWorkflowDBError(t *testing.T) {
	jsonData, _ := os.ReadFile(validWorkflowFile)
	req, _ := http.NewRequest("GET", "/generateWorkflow", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}

// Testing generateJSCode endpoint for hints

func testGenerateValidHint(t *testing.T) {
	jsonData, _ := os.ReadFile(validHintFile)
	req, _ := http.NewRequest("GET", "/generateHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusOK, response.Result().StatusCode)
	}
}

func testGenerateMalformedHint(t *testing.T) {
	jsonData, _ := os.ReadFile(malformedHintFile)
	req, _ := http.NewRequest("GET", "/generateHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGenerateEmptyHint(t *testing.T) {
	req, _ := http.NewRequest("GET", "/generateHint", bytes.NewBuffer([]byte{}))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusBadRequest, response.Result().StatusCode)
	}
}

func testGenerateHintDBError(t *testing.T) {
	jsonData, _ := os.ReadFile(validHintFile)
	req, _ := http.NewRequest("GET", "/generateHint", bytes.NewBuffer(jsonData))

	response := executeRequest(req)
	if response.Result().StatusCode != http.StatusFailedDependency {
		t.Errorf("Expected status code %d. Got %d\n", http.StatusFailedDependency, response.Result().StatusCode)
	}
}
