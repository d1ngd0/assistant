package v1

const RoleUser = "user"

type Message struct {
	Content string `json:"content"`
	Role    string `json:"role"`
	Thought string `json:"thought"`
}

func DefaultMessage() Message {
	return Message{
		Content: "",
		Thought: "",
		Role:    RoleUser,
	}
}

func StringMsg(msg string) Message {
	message := DefaultMessage()
	message.Content = msg
	return message
}

func (m *Message) Validate() error {
	if m.Content == "" && m.Thought == "" {
		return OneOfRequiredError("content", "thought")
	}

	return nil
}
