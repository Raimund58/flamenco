package worker

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"

	"projects.blender.org/studio/flamenco/internal/worker/mocks"
)

func TestWorker_ShutdownRequested(t *testing.T) {
	t.Run("multiple calls to ShutDownRequested should not result in panic", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		flamencoClient := mocks.NewMockFlamencoClient(ctrl)
		runner := mocks.NewMockTaskRunner(ctrl)
		w := NewWorker(flamencoClient, runner)

		ctx := context.Background()
		w.ShutdownRequested(ctx)
		w.ShutdownRequested(ctx)
	})

}
