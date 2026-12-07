package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"repo-stat/collector/internal/usecase"
	"repo-stat/contracts/events"
)

type Commands struct {
	collect *usecase.Collect
}

func NewCommands(collect *usecase.Collect) *Commands {
	return &Commands{collect: collect}
}

func (h *Commands) Handle(ctx context.Context, value []byte) error {
	var cmd events.CollectCommand
	if err := json.Unmarshal(value, &cmd); err != nil {
		return fmt.Errorf("decode command: %w", err)
	}
	if cmd.Command != events.CommandCollectAll {
		return fmt.Errorf("unknown command %q", cmd.Command)
	}
	return h.collect.Execute(ctx)
}
