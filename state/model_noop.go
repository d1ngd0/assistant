package state

import (
	"context"

	v1 "github.com/d1ngd0/assistant/types/v1"
)

const ModelTypeNoOp = "noop"

// NoOpModel is a model that just returns with the fact that it is a no op model.
func NoOpModel(ctx context.Context, msgs []v1.Message, stream bool, sync ResponseSync) error {
	return sync(v1.StringMsg("This is a no op model"), true)
}
