// TODO: return response and/or error; handle error in root handler
package apis

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	Hint "src/pkg/hint"
	"src/pkg/utils"
	Workflow "src/pkg/workflow"
)

const (
	// Workflow endpoints
	getAllWorkflowsEndpoint            = "/getAllWorkflows"
	getAllWorkflowsInfoEndpoint        = "/getAllWorkflowsInfo"
	getWorkflowByIdEndpoint            = "/getWorkflowById"
	getWorkflowByIdAndLanguageEndpoint = "/getWorkflowByIdAndLanguage"
	createWorkflowEndpoint             = "/createWorkflow"
	replaceWorkflowEndpoint            = "/replaceWorkflow"
	overwriteWorkflowEndpoint          = "/overwriteWorkflow"
	deleteWorkflowEndpoint             = "/deleteWorkflow"
	// Hint endpoints
	getAllHintsEndpoint            = "/getAllHints"
	getAllHintsInfoEndpoint        = "/getAllHintsInfo"
	getHintByIdAndLanguageEndpoint = "/getHintByIdAndLanguage"
	replaceHintEndpoint            = "/replaceHint"
	getHintByIdEndpoint            = "/getHintById"
	createHintEndpoint             = "/createHint"
	overwriteHintEndpoint          = "/overwriteHint"
	deletehintEndpoint             = "/deleteHint"
	// General endpoints
	generateWorkflowEndpoint = "/generateWorkflow"
	generateHintsEndpoint    = "/generateHints"
	// CORS origin
	origin = "*"
)

type (
	rootHandler func(http.ResponseWriter, *http.Request) error
)

func (fn rootHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := fn(w, r)
	if err == nil {
		return
	}

	log.Printf("An error occurred: %v\n%s", err, err.Error())
}

func endpointHandler(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Methods", "GET")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Max-Age", "3600")
		w.WriteHeader(http.StatusNoContent)
		return nil
	case http.MethodPost:
		w.Header().Set("Access-Control-Allow-Origin", origin)
		switch r.URL.Path {
		case generateWorkflowEndpoint:
			generateWorkflow(w, r)
		case createWorkflowEndpoint:
			createWorkflow(w, r)
		case replaceWorkflowEndpoint:
			replaceWorkflow(w, r)
		case overwriteWorkflowEndpoint:
			overwriteWorkflow(w, r)
		case generateHintsEndpoint:
			generateHints(w, r)
		case createHintEndpoint:
			createHint(w, r)
		case overwriteHintEndpoint:
			overwriteHint(w, r)
		case replaceHintEndpoint:
			replaceHint(w, r)
		case deleteWorkflowEndpoint:
			deleteWorkflow(w, r)
		case deletehintEndpoint:
			deleteHint(w, r)
		}
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", origin)
		switch r.URL.Path {
		case getAllWorkflowsEndpoint:
			getAllWorkflows(w, r)
		case getAllWorkflowsInfoEndpoint:
			getAllWorkflowsInfo(w, r)
		case getWorkflowByIdEndpoint:
			getWorkflowById(w, r)
		case getWorkflowByIdAndLanguageEndpoint:
			getWorkflowByIdAndLanguage(w, r)
		case getAllHintsEndpoint:
			getAllHints(w, r)
		case getAllHintsInfoEndpoint:
			getAllHintsInfo(w, r)
		case getHintByIdAndLanguageEndpoint:
			getHintByIdAndLanguage(w, r)
		case getHintByIdEndpoint:
			getHintById(w, r)
		}
	default:
		return fmt.Errorf("unrecognize method %s", r.Method)
	}
	return nil
}

func generateIntoJSCode[Doc utils.IntroEntity](w http.ResponseWriter, r *http.Request) {
	buf := new(bytes.Buffer)
	buf.ReadFrom(r.Body)
	body := buf.Bytes()

	fmt.Println("Received POST request with body:", string(body))

	document, err := utils.FromJson[Doc]([]byte(body))

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
	}

	introJSCode, err := document.GenerateIntroJSCode("en")
	if err != nil {
		w.Write([]byte(err.Error()))
	}

	// Send a response back to the client
	w.Write([]byte(introJSCode))
}

func generateWorkflow(w http.ResponseWriter, r *http.Request) {
	generateIntoJSCode[Workflow.Workflow](w, r)
}

func generateHints(w http.ResponseWriter, r *http.Request) {
	generateIntoJSCode[Hint.Hint](w, r)
}
