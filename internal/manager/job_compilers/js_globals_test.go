package job_compilers

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFrameChunkerHappyBlenderStyle(t *testing.T) {
	chunks, err := jsFrameChunker("1..10,20..25,40,3..8", 4)
	assert.NoError(t, err)
	assert.Equal(t, []string{"1-4", "5-8", "9,10,20,21", "22-25", "40"}, chunks)
}

func TestFrameChunkerHappySmallInput(t *testing.T) {
	// No frames, should be an error
	_, err := jsFrameChunker("   ", 4)
	assert.ErrorIs(t, err, ErrInvalidRange{Message: "empty range"})

	// Just one frame.
	chunks, err := jsFrameChunker("47", 4)
	assert.NoError(t, err)
	assert.Equal(t, []string{"47"}, chunks)

	// Just one range of exactly one chunk.
	chunks, err = jsFrameChunker("1-3", 3)
	assert.NoError(t, err)
	assert.Equal(t, []string{"1-3"}, chunks)
}

func TestFrameChunkerHappyRegularStyle(t *testing.T) {
	chunks, err := jsFrameChunker("1-10,20-25,40", 4)
	assert.NoError(t, err)
	assert.Equal(t, []string{"1-4", "5-8", "9,10,20,21", "22-25", "40"}, chunks)
}

func TestFrameChunkerHappyExtraWhitespace(t *testing.T) {
	chunks, err := jsFrameChunker(" 1  .. 10,\t20..25\n,40   ", 4)
	assert.NoError(t, err)
	assert.Equal(t, []string{"1-4", "5-8", "9,10,20,21", "22-25", "40"}, chunks)
}

func TestFrameChunkerUnhappy(t *testing.T) {
	_, err := jsFrameChunker(" 1 10", 4)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "1 10")
}

func TestFrameRangeExplode(t *testing.T) {
	frames, err := frameRangeExplode("1..10,20..25,40")
	assert.NoError(t, err)
	assert.Equal(t, []int{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		20, 21, 22, 23, 24, 25, 40,
	}, frames)
}

func TestJSCountChunkSize(t *testing.T) {
	tests := []struct {
		name    string
		chunk   string
		want    int
		wantErr bool
	}{
		// Bad cases.
		{"empty", "", 0, true},
		{"negative", "-5", 0, true},
		{"space", " ", 0, true},
		{"no-comma", "5 10", 0, true},
		{"no-numbers", "start-end", 0, true},
		// Good cases.
		{"single", "4", 1, false},
		{"multiple", "4,5,10", 3, false},
		{"onerange", "1-4", 4, false},
		{"tworange", "1-4,10-12", 7, false},
		{"overlap", "1-6,3-12", 12, false},
		{"space-around", "  1-5\t", 5, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := jsCountChunkSize(tt.chunk)
			if (err != nil) != tt.wantErr {
				t.Errorf("jsCountChunkSize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("jsCountChunkSize() = %v, want %v", got, tt.want)
			}
		})
	}
}
