package ui

import (
	"net/http"
	"uuid"

	"github.com/d1ngd0/assistant/state"
	v1 "github.com/d1ngd0/assistant/types/v1"
)

func ServePrompt(models *state.ModelRegistery, sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		input := req.FormValue("prompt")

		session := sessions.Fetch(req.FormValue("session"))
		model, err := models.Get(req.FormValue("model"))
		if err != nil {
			R500(w, req, err)
			return
		}

		session.Push(v1.StringMsg(input))
		err = model.Send(req.Context(), session.Messages(), true, session.Sync(uuid.New().String()))
		if err != nil {
			R500(w, req, err)
			return
		}
	})
}
