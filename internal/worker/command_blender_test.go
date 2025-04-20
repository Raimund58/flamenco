package worker

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/assert"

	"projects.blender.org/studio/flamenco/pkg/api"
)

// SPDX-License-Identifier: GPL-3.0-or-later

func TestCmdBlenderSimpleCliArgs(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	ce, mocks := testCommandExecutor(t, mockCtrl)

	taskID := "1d54c6fe-1242-4c8f-bd63-5a09e358d7b6"
	cmd := api.Command{
		Name: "blender",
		Parameters: map[string]interface{}{
			"exe":        "/path/to/blender",
			"argsBefore": []string{"--background"},
			"blendfile":  "file.blend",
			"args":       []string{"--render-output", "/frames"},
		},
	}

	cliArgs := []string{"--background", "file.blend", "--render-output", "/frames"}
	mocks.cli.EXPECT().CommandContext(gomock.Any(), "/path/to/blender", cliArgs).Return(nil)

	err := ce.cmdBlenderRender(context.Background(), zerolog.Nop(), taskID, cmd)
	assert.Equal(t, ErrNoExecCmd, err, "nil *exec.Cmd should result in ErrNoExecCmd")
}

func TestCmdBlenderCliArgsInExeParameter(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	ce, mocks := testCommandExecutor(t, mockCtrl)

	// Just use backslashes even when we're testing on Linux/macOS. Backslashes
	// are always causing issues, so it's better to test with those on other
	// platforms as well. Even when the resulting command cannot be run, every
	// platform should be able to at least make the backslashes survive any
	// processing.
	exe := `D:\Blender_3.2_stable\blender.exe`

	taskID := "1d54c6fe-1242-4c8f-bd63-5a09e358d7b6"
	cmd := api.Command{
		Name: "blender",
		Parameters: map[string]interface{}{
			"exe": exe,
			// This intentionally starts with a space (should be ignored) and has
			// quoted text within quoted text:
			"exeArgs":    ` --factory-startup --python-expr "import bpy; print(\"hello world\")"`,
			"argsBefore": []string{"-no-audio"},
			"blendfile":  "file with spaces.blend",
			"args":       []string{"--debug"},
		},
	}

	mocks.cli.EXPECT().CommandContext(gomock.Any(),
		exe,                                // from 'exe'
		"--factory-startup",                // from 'exeArgs'
		"--python-expr",                    // from 'exeArgs'
		`import bpy; print("hello world")`, // from 'exeArgs'
		"-no-audio",                        // from 'argsBefore'
		"file with spaces.blend",           // from 'blendfile'
		"--debug",                          // from 'args'
	).Return(nil)

	err := ce.cmdBlenderRender(context.Background(), zerolog.Nop(), taskID, cmd)
	assert.Equal(t, ErrNoExecCmd, err, "nil *exec.Cmd should result in ErrNoExecCmd")
}

func TestCmdBlenderNoBlendfile(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	ce, mocks := testCommandExecutor(t, mockCtrl)

	taskID := "1d54c6fe-1242-4c8f-bd63-5a09e358d7b6"
	cmd := api.Command{
		Name: "blender",
		Parameters: map[string]interface{}{
			"exe":        "/path/to/blender",
			"argsBefore": []string{"--background"},
			"blendfile":  "", // Empty blendfile should be skipped.
			"args":       []string{"--render-output", "/frames"},
		},
	}

	cliArgs := []string{"--background", "--render-output", "/frames"}
	mocks.cli.EXPECT().CommandContext(gomock.Any(), "/path/to/blender", cliArgs).Return(nil)

	err := ce.cmdBlenderRender(context.Background(), zerolog.Nop(), taskID, cmd)
	assert.Equal(t, ErrNoExecCmd, err, "nil *exec.Cmd should result in ErrNoExecCmd")
}

func TestProcessLineBlender(t *testing.T) {
	ctx := context.Background()
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	ce, mocks := testCommandExecutor(t, mockCtrl)
	taskID := "c194ea21-1fda-46f6-bc9a-34bd302cfb19"

	// This shouldn't call anything on the mocks.
	ce.processLineBlender(ctx, log.Logger, taskID, "starting Blender")

	// This should be recognised as produced output.
	mocks.listener.EXPECT().OutputProduced(ctx, taskID, "/path/to/file.exr")
	ce.processLineBlender(ctx, log.Logger, taskID, "Saved: '/path/to/file.exr'")
}

func TestProcessLineBlender_CrashLogs(t *testing.T) {
	ctx := context.Background()
	ce, _ := testCommandExecutor(t, gomock.NewController(t))
	taskID := "test-task-id"
	logger := zerolog.Nop()

	tests := []struct {
		name     string
		lines    []string
		expected string
	}{
		{
			name: "crash followed by quit clears crash log",
			lines: []string{
				"Writing: /tmp/blender.crash.txt",
				"Blender quit",
			},
			expected: "",
		},
		{
			name:     "basic crash log",
			lines:    []string{"Writing: error.crash.txt"},
			expected: "error.crash.txt",
		},
		{
			name:     "windows path",
			lines:    []string{`Writing: C:\temp\blender.crash.txt`},
			expected: `C:\temp\blender.crash.txt`,
		},

		{
			name:     "no match - ignored",
			lines:    []string{"Normal blender output"},
			expected: "",
		},
		{
			name:     "linux absolute path",
			lines:    []string{"Writing: /home/user/blender/blender.crash.txt"},
			expected: "/home/user/blender/blender.crash.txt",
		},
		{
			name:     "double .crash.txt",
			lines:    []string{`Writing: somehow.crash.txt.blend.crash.txt`},
			expected: `somehow.crash.txt.blend.crash.txt`,
		},
		{
			name:     "linux double quoted path file",
			lines:    []string{`Writing: "blender".crash.txt`},
			expected: `"blender".crash.txt`,
		},

		{
			name:     "path with non-ASCII characters",
			lines:    []string{`Writing: /home/एक्सप्लोर करा/एक्सप्लोर.crash.txt`},
			expected: "/home/एक्सप्लोर करा/एक्सप्लोर.crash.txt",
		},
		{
			name:     "relative linux path",
			lines:    []string{"Writing: ./blender/blender.crash.txt"},
			expected: "./blender/blender.crash.txt",
		},
		{
			name:     "home directory path",
			lines:    []string{"Writing: ~/blender/blender.crash.txt"},
			expected: "~/blender/blender.crash.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ce.lastBlenderCrashLogPath = "" 

			for _, line := range tt.lines {
				ce.processLineBlender(ctx, logger, taskID, line)
			}

			if ce.lastBlenderCrashLogPath != tt.expected {
				t.Errorf("unexpected crash log path. Expected %q, got %q", tt.expected, ce.lastBlenderCrashLogPath)
			}
		})
	}
}

func TestHandleBlenderCrashLog_FileNotFound(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Setenv(workerNameEnvVariable, "test-worker")

	ce, mocks := testCommandExecutor(t, ctrl)
	ce.lastBlenderCrashLogPath = "/tmp/does-not-exist.crash.txt"
	taskID := "task-123"

	expectedPattern := "Worker test-worker: Failed to read Blender crash log from /tmp/does-not-exist.crash.txt: "

	mocks.listener.EXPECT().
		LogProduced(ctx, taskID, gomock.Any()).
		DoAndReturn(func(ctx context.Context, taskID string, message string) error {
			assert.Contains(t, message, expectedPattern)
			return nil
		})

	ce.handleBlenderCrashLog(ctx, zerolog.Nop(), taskID)
}
