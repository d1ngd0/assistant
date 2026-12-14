package client

import (
	"errors"
	"io"
	"net/http"
)

const (
	HeaderErrorClass = "X-Error-Class"
)

type Client struct {
	// httpClient is the client we use for communicating with the endpoint
	httpClient *http.Client

	// endpoint
	endpoint string
}

var (
	// defaultOptions specifies the options which com when you run New. These are always included
	// and can be over-written when you specify something else.
	defaultOptions = []ConfigOption{
		SetEndpoint("http://localhost:8080"),
		SetHTTPClient(http.DefaultClient),
	}
)

// Error Block
var (
	// ErrNotFound is an error returned when the requested resource is not found
	ErrNotFound = errors.New("resource not found")
)

// New creates a new Client
func New(opts ...ConfigOption) (*Client, error) {
	var client Client

	for _, opt := range append(defaultOptions, opts...) {
		if err := opt.apply(&client); err != nil {
			return nil, err
		}
	}

	return &client, nil
}

// ConfigOption are used to configure the client when calling new
type ConfigOption interface {
	apply(*Client) error
}

// optionsFn implements the [ConfigOption] interface so a function can implement the interface
type optionsFn func(*Client) error

// [ConfigOption.apply] implementation
func (o optionsFn) apply(c *Client) error {
	return o(c)
}

// SetHTTPClient sets the httpclient used instead of using [http.DefaultClient]
func SetHTTPClient(client *http.Client) ConfigOption {
	return optionsFn(func(c *Client) error {
		c.httpClient = client
		return nil
	})
}

// SetEndpoint specifies where the assistant API is actually running
func SetEndpoint(endpoint string) ConfigOption {
	return optionsFn(func(c *Client) error {
		if endpoint == "" {
			return errors.New("endpoint can not be empty")
		}

		if endpoint[len(endpoint)-1] == '/' {
			endpoint = endpoint[0 : len(endpoint)-1]
		}

		c.endpoint = endpoint
		return nil
	})
}

// Do returns
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, ErrorFromResponse(resp)
}

func ErrorFromResponse(resp *http.Response) error {
	switch resp.Header.Get(HeaderErrorClass) {
	case "":
		return nil
	default:
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		return errors.New(string(b))
	}
}
