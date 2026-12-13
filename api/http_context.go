package api

import (
	"encoding/json/v2"
	"io"
	"net/http"

	"github.com/d1ngd0/assistant/state"
	v1 "github.com/d1ngd0/assistant/types/v1"
)

func ContextHandler(sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		name := req.PathValue("session")
		if name == "" {
			R404(rw)
			return
		}

		session, ok := sessions.Get(name)
		if !ok {
			R404(rw)
			return
		}

		b, err := json.Marshal(session.Messages())
		if err != nil {
			R500(rw, err)
			return
		}

		_, _ = rw.Write(b)
	})
}

func ContextAppendHandler(sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		name := req.PathValue("session")
		if name == "" {
			R404(rw)
			return
		}
		session := sessions.Fetch(name)

		b, err := io.ReadAll(req.Body)
		if err != nil {
			R500(rw, err)
			return
		}

		body := v1.DefaultMessage()
		if err := json.Unmarshal(b, &body); err != nil {
			R500(rw, err)
			return
		}

		if body.Content == "" {
			R400(rw, v1.RequiredError("message"))
			return
		}

		session.Push(body)
		rw.WriteHeader(http.StatusCreated)
	})
}
