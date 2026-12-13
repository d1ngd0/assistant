package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"uuid"

	"github.com/d1ngd0/assistant/state"
	v1 "github.com/d1ngd0/assistant/types/v1"
)

// PromptHandler takes a [Prompt] payload as a json body
// URI: /prompt
// Methods: PUT, POST
func PromptHandler(sessions *state.Sessions, models *state.ModelRegistery) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			R500(w, err)
			return
		}

		prompt := v1.DefaultPrompt()
		if err := json.Unmarshal(b, &prompt); err != nil {
			R500(w, err)
			return
		}

		if err := prompt.Validate(); err != nil {
			R400(w, err)
			return
		}

		session := sessions.Fetch(prompt.Session)
		model, err := models.Get(prompt.Model)
		if err != nil {
			switch {
			case errors.Is(err, state.ErrModelNotFound):
				R400(w, err)
			default:
				R500(w, err)
			}
			return
		}

		session.Push(prompt.Message)
		err = model.Send(req.Context(), session.Messages(), true, session.Sync(uuid.New().String()))
		if err != nil {
			R500(w, err)
			return
		}
	})
}
