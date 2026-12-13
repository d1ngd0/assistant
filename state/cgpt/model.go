package cgpt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"

	"github.com/d1ngd0/assistant/state"
	v1 "github.com/d1ngd0/assistant/types/v1"
	"github.com/spf13/viper"
)

const (
	OpenAIEndpoint   = "https://api.openai.com"
	PhaseCommentary  = "commentary"
	PhaseFinalAnswer = "final_answer"
	MessageType      = "message"
)

type Config struct {
	// Model is the OpenAI model that we want to use when making requests
	Model string `mapstructure:"model"`

	// ApiKey is used to authenticate the request
	ApiKey string `mapstructure:"apiKey"`
}

func (c *Config) Validate() error {
	if c.Model == "" {
		return errors.New("must supply model")
	}

	if c.ApiKey == "" {
		return errors.New("must supply apiKey")
	}

	return nil
}

// Model implements [state.Model] and is used to work with an OpenAI model
type Model struct {
	client   *http.Client
	endpoint string
	model    string
	apiKey   string
}

var _ state.Model = (*Model)(nil)

// New implements [state.ModelConstructor] and creates a new model from the viper config
// passed into it.
func New(config *viper.Viper) (state.Model, error) {
	var modelConf Config
	if err := config.Unmarshal(&modelConf); err != nil {
		return nil, fmt.Errorf("parsing OpenAI config: %w", err)
	}

	if err := modelConf.Validate(); err != nil {
		return nil, fmt.Errorf("invalid OpenAI config: %w", err)
	}

	return &Model{
		client:   http.DefaultClient,
		endpoint: OpenAIEndpoint,
		model:    modelConf.Model,
		apiKey:   modelConf.ApiKey,
	}, nil
}

// Here we ensure the New function is a model constructor
var _ state.ModelConstructor = New

type EasyInputMessage struct {
	Content string `json:"content"`
	Role    string `json:"role"`
	Phase   string `json:"phase"`
	Type    string `json:"type"`
}

type Request struct {
	Model string
	Input []EasyInputMessage
}

type Response struct {
	ID     string       `json:"id"`
	Output []OutputItem `json:"output"`
}

type OutputItem json.RawMessage

type OutputMessage struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Role    string `json:"role"`
	Status  string `json:"status"`
	Type    string `json:"type"`
	Phase   string `json:"phase"`
}

// Type returns the type the Output Item is
func (oi OutputItem) Type() (string, error) {
	var t = struct {
		T string `json:"type"`
	}{}

	if err := json.Unmarshal([]byte(oi), &t); err != nil {
		return "", err
	}

	return t.T, nil
}

func (oi OutputItem) ToMessage() (bool, v1.Message) {
	return false, v1.Message{}
}

// Send implements [state.Model].
func (m *Model) Send(ctx context.Context, msgs []v1.Message, stream bool, sync state.ResponseSync) error {
	var request = Request{
		Model: m.model,
		Input: MsgToEasyInputMsgs(msgs),
	}
	var _ = request

	// TODO: you were here
	return nil
}

func (m *Model) do[T any](uri string, method string, body any) (*T, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("could not marshal OpenAI context: %w", err)
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		fmt.Sprintf("%s/v1/responses", OpenAIEndpoint),
		reader,
	)
	if err != nil {
		return nil, fmt.Errorf("could not build request: %w", err)
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed to recieve response: %w", err)
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var respBody = reflect.New(reflect.TypeFor[T]()).Interface().(*T)
	if err := json.Unmarshal(b, respBody); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	return respBody, nil
}

// MsgToEasyInputMsgs takes in a [state.Message] slice and returns an
// EasyInputMessage slice
func MsgToEasyInputMsgs(msgs []v1.Message) []EasyInputMessage {
	var context []EasyInputMessage
	for _, msg := range msgs {
		if thought := msg.Thought; thought != "" {
			context = append(context, EasyInputMessage{
				Content: thought,
				Role:    msg.Role,
				Phase:   PhaseCommentary,
				Type:    MessageType,
			})
		}

		context = append(context, EasyInputMessage{
			Content: msg.Content,
			Role:    msg.Role,
			Phase:   PhaseFinalAnswer,
			Type:    MessageType,
		})
	}
	return context
}
