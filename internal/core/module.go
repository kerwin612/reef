package core

import "net/http"

// Module is the interface that all Reef modules must implement.
type Module interface {
	Name() string
	RegisterRoutes(mux *http.ServeMux)
	Start() error
	Stop() error
}
