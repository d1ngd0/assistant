package v1

type Session struct {
	Name    string    `json:"name"`
	Context []Message `json:"context"`
}

func DefaultSession() Session {
	return Session{}
}

func (s *Session) Validate() error {
	if s.Name == "" {
		return RequiredError("name")
	}

	return nil
}
