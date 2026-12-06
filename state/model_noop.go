package state

import (
	"context"
)

const ModelTypeNoOp = "noop"

const RoleUser = "user"

type Msg struct {
	role    string
	content string
	thought string
}

func MessageToMsg(msg Message) Msg {
	switch msg := msg.(type) {
	case *Msg:
		return *msg
	default:
		return Msg{
			role:    msg.Role(),
			content: msg.Content(),
			thought: msg.Thought(),
		}
	}
}

func StringMsg(msg string) *Msg {
	return &Msg{
		role:    RoleUser,
		content: msg,
		thought: "",
	}
}

func NewMsg(role, content, thought string) *Msg {
	return &Msg{
		role:    role,
		content: content,
		thought: thought,
	}
}

// Content implements [Message].
func (s *Msg) Content() string {
	return s.content
}

// Role implements [Message].
func (s *Msg) Role() string {
	return s.role
}

// Thought implements [Message].
func (s *Msg) Thought() string {
	return s.thought
}

var _ Message = (*Msg)(nil)

// NoOpModel is a model that just returns with the fact that it is a no op model.
func NoOpModel(ctx context.Context, msgs []Message, stream bool, sync ResponseSync) error {
	return sync(StringMsg("This is a no op model"), true)
}
