package v1

// Prompt is the payload the prompt handler takes.
type Prompt struct {
	Session string  `json:"session"`
	Model   string  `json:"model"`
	Message Message `json:"message"`
}

func DefaultPrompt() Prompt {
	return Prompt{}
}

func (p *Prompt) Validate() error {
	if p.Session == "" {
		return RequiredError("session")
	}

	if p.Model == "" {
		return RequiredError("model")
	}

	if err := p.Message.Validate(); err != nil {
		return err
	}

	return nil
}
