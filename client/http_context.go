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

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	return respIntoMany[v1.Message](resp.Body)
}
