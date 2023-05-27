package apis

import (
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/", rootHandler(endpointHandler))
}
