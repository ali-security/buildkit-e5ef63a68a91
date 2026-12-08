//go:build linux

package runcexecutor

import (
	"context"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	w := &runcExecutor{
		running: make(map[string]chan error),
	}
	for _, id := range []string{"../escape", "../../escape", "a/b", "abc-123"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
		require.Empty(t, w.running)
	}
}
