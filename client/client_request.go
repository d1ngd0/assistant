package client

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
)

const ApiV1 = "/api/v1"

// bodyFrom takes any type that can be marshaled into json, and returns
// an io.Reader.
func bodyFrom[T any](v *T) (io.Reader, error) {
	var b bytes.Buffer
	if err := json.UnmarshalRead(&b, v); err != nil {
		return nil, err
	}

	return &b, nil
}

// respInto is used to turn the response into the type you want
func respInto[T any](r io.Reader) (T, error) {
	var val T
	err := json.UnmarshalRead(r, &val)
	return val, err
}

// respIntoMany returns a response from an array
func respIntoMany[T any](r io.Reader) ([]T, error) {
	val := make([]T, 0)
	err := json.UnmarshalRead(r, &val)
	return val, err
}

// at returns a url string with the endpoint prefixed to the
// provided pattern. Any vars passed in are formated using golangs
// fmt rules.
func (c *Client) at(pattern string, vars ...any) string {
	if pattern != "" && pattern[0] != '/' {
		pattern = "/" + pattern
	}

	return fmt.Sprintf("%s"+pattern, append([]any{c.endpoint}, vars...)...)
}

// atV1 is used to create a url which is prepended with the endpoint and
// the version prefix.
func (c *Client) atV1(pattern string, vars ...any) string {
	if pattern != "" && pattern[0] != '/' {
		pattern = "/" + pattern
	}

	return c.at("%s"+pattern, append([]any{ApiV1}, vars...)...)
}
