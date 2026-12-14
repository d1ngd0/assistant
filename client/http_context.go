package client

import (
	"net/http"

	v1 "github.com/d1ngd0/assistant/types/v1"
)

// Context returns the messages that exist in the current session
func (c *Client) Context(session string) ([]v1.Message, error) {
	req, err := http.NewRequest(http.MethodGet, c.atV1("session/%s/context", session), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	return respIntoMany[v1.Message](resp.Body)
}

func (c *Client) AppendMessage(session string, msg v1.Message) error {
	body, err := bodyFrom(&msg)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.atV1("session/%s/context", session), body)
	if err != nil {
		return err
	}

	_, err = c.Do(req)
	return err
}
