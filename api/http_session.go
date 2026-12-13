package api

import (
	"encoding/json/v2"
	"io"
	"net/http"

	"github.com/d1ngd0/assistant/state"
	v1 "github.com/d1ngd0/assistant/types/v1"
)

func SessionsHandler(sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		names := sessions.Names()
		if names == nil {
			names = make([]string, 0)
		}

		b, err := json.Marshal(names)
		if err != nil {
			R500(w, err)
			return
		}

		// TODO: Add pagination logic

		_, _ = w.Write(b)
	})
}

func ExportSessionHandler(sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		var payload v1.Session
		payload.Name = req.PathValue("session")
		if payload.Name == "" {
			R404(rw)
			return
		}

		session, exists := sessions.Get(payload.Name)
		if !exists {
			R404(rw)
			return
		}
		payload.Context = session.Messages()

		b, err := json.Marshal(payload)
		if err != nil {
			R500(rw, err)
			return
		}

		_, _ = rw.Write(b)
	})
}

func ImportSessionHandler(sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			R500(rw, err)
			return
		}

		var payload v1.Session
		if err := json.Unmarshal(b, &payload); err != nil {
			R500(rw, err)
			return
		}

		session := sessions.Fetch(payload.Name)
		session.Reset(payload.Context...)
		rw.WriteHeader(http.StatusNoContent)
	})
}
