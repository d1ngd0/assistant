package ui

import (
	"net/http"
	"strconv"

	"github.com/d1ngd0/assistant/state"
	"golang.org/x/net/websocket"
)

func ServeContextMessage(sessions *state.Sessions) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		name := req.PathValue("session")
		if name == "" {
			R404(rw, req)
			return
		}

		stringIndex := req.PathValue("index")
		if name == "" {
			R404(rw, req)
			return
		}

		index, err := strconv.Atoi(stringIndex)
		if err != nil {
			R404(rw, req)
			return
		}

		session := sessions.Fetch(name)
		websocket.Handler(HandleWSContextMessage(session, index)).ServeHTTP(rw, req)
	})
}

func HandleWSContextMessage(session *state.Session, index int) websocket.Handler {
	return func(ws *websocket.Conn) {
		for {
			select {
			case <-ws.Request().Context().Done():
				return
			// TODO: We need a more advanced version of event notification than
			// SoMeThiNG cHaNgED
			case <-session.Wait():
			}

			msg, ok := session.ActiveMessage(index)
			if !ok {
				continue
			}

			SendWS(ws, "msg.html", msgCtx{
				Session: session.Name,
				Index:   index,
				Msg:     &msg,
			})
		}
	}

}
