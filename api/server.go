package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/d1ngd0/assistant/state"
	v1 "github.com/d1ngd0/assistant/types/v1"
)

// tmpl creates a set of templates from the
var (
	Log  *log.Logger
	ELog *log.Logger
)

// must returns the value when no error is present, otherwise it panics
func must[T any](v T, err error) T {
	if err != nil {
		panic(err.Error())
	}
	return v
}

// LoadRoutes specifies all of the route available for the ui. If the ui has a page
// and you want to find it, it better be in this list. Nothing is hidden from you.
func LoadRoutes(mux *http.ServeMux, models *state.ModelRegistery, sessions *state.Sessions) *http.ServeMux {
	mux.Handle("/session/{session}/context", MapMethod(
		WithMethod(http.MethodGet, ContextHandler(sessions)),
		WithMethod(http.MethodPost, ContextAppendHandler(sessions)),
	))
	mux.Handle("/sessions", MapMethod(
		WithMethod(http.MethodGet, SessionsHandler(sessions)),
		WithMethod(http.MethodPost, ImportSessionHandler(sessions)),
	))

	mux.Handle("/session/{session}", MapMethod(
		WithMethod(http.MethodGet, ExportSessionHandler(sessions)),
	))

	mux.Handle("/prompt", MapMethod(
		WithMethod(http.MethodPost, PromptHandler(sessions, models)),
	))

	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		R404(w)
	}))

	return mux
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func ErrString(msg string) ErrorResponse {
	return ErrorResponse{
		Error: msg,
	}
}

func errResponse[T error](rw http.ResponseWriter, err v1.Error[T]) {
	rw.Header().Add("X-Error-Class", err.Class)
	rw.Header().Add("Content-Type", "application/json")

	rw.WriteHeader(err.Code)
	b := must(json.Marshal(err))
	_, _ = rw.Write(b)
}

// R404 is the 404 response for the API
func R404(rw http.ResponseWriter) {
	errResponse(rw, v1.Err(http.StatusNotFound, v1.ErrorNotFound{}))
}

// R404 is the 404 response for the API
func R500(rw http.ResponseWriter, err error) {
	errResponse(rw, v1.Err(http.StatusInternalServerError, err))
}

func R400(rw http.ResponseWriter, err error) {
	errResponse(rw, v1.Err(http.StatusBadRequest, err))
}

type MethodBundle struct {
	method  string
	handler http.Handler
}

func WithMethod(method string, handler http.Handler) MethodBundle {
	return MethodBundle{
		method:  method,
		handler: handler,
	}
}

func MapMethod(handlers ...MethodBundle) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, handler := range handlers {
			if r.Method == handler.method {
				handler.handler.ServeHTTP(w, r)
				return
			}
		}

		R404(w)
	})
}
