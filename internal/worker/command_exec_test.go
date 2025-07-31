package worker

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"projects.blender.org/studio/flamenco/pkg/api"
)

func TestCmdExecSimpleCliArgs(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	ce, mocks := testCommandExecutor(t, mockCtrl)

	taskID := "1d54c6fe-1242-4c8f-bd63-5a09e358d7b6"
	cliArgs := []string{"--arg", "value", "value with spaces"}
	env := []string{"ENVVAR=more spaces"}
	cmd := api.Command{
		Name: "arbitrary cmd",
		Parameters: map[string]interface{}{
			"exe":  "/path/to/exe",
			"args": cliArgs,
			"env":  env,
		},
	}

	mocks.cli.EXPECT().CommandContext(gomock.Any(), "/path/to/exe", cliArgs, env).Return(nil)

	err := ce.cmdExec(context.Background(), zerolog.Nop(), taskID, cmd)
	assert.Equal(t, ErrNoExecCmd, err, "nil *exec.Cmd should result in ErrNoExecCmd")
}
