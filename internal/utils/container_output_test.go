// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

package utils

import (
	"encoding/json"
	"io"
	"sync"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/docker/docker/pkg/jsonmessage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessDiffOutput(t *testing.T) {
	t.Run("processes valid diff entries", func(t *testing.T) {
		input := []DiffEntry{
			{
				Type:      "table",
				Status:    "Different",
				DiffDdl:   "ALTER TABLE test;",
				GroupName: "public",
			},
			{
				Type:      "extension",
				Status:    "Different",
				DiffDdl:   "CREATE EXTENSION test;",
				GroupName: "public",
			},
		}
		inputBytes, err := json.Marshal(input)
		require.NoError(t, err)

		output, err := ProcessDiffOutput(inputBytes)

		assert.NoError(t, err)
		assert.Contains(t, string(output), "ALTER TABLE test;")
		assert.Contains(t, string(output), "CREATE EXTENSION test;")
	})

	t.Run("filters out internal schemas", func(t *testing.T) {
		input := []DiffEntry{
			{
				Type:      "table",
				Status:    "Different",
				DiffDdl:   "ALTER TABLE test;",
				GroupName: "auth",
			},
			{
				Type:      "extension",
				Status:    "Different",
				DiffDdl:   "CREATE EXTENSION test;",
				GroupName: "auth",
			},
		}
		inputBytes, err := json.Marshal(input)
		require.NoError(t, err)

		output, err := ProcessDiffOutput(inputBytes)

		assert.NoError(t, err)
		assert.Nil(t, output)
	})
}

func TestProcessPullOutput(t *testing.T) {
	t.Run("processes docker pull messages", func(t *testing.T) {
		messages := []jsonmessage.JSONMessage{
			{Status: "Pulling from library/postgres"},
			{ID: "layer1", Status: "Pulling fs layer"},
			{ID: "layer1", Status: "Downloading", Progress: &jsonmessage.JSONProgress{Current: 50, Total: 100}},
			{ID: "layer2", Status: "Pulling fs layer"},
			{ID: "layer2", Status: "Downloading", Progress: &jsonmessage.JSONProgress{Current: 75, Total: 100}},
		}

		// Create a pipe to write messages
		r, w := io.Pipe()
		enc := json.NewEncoder(w)
		go func() {
			for _, msg := range messages {
				err := enc.Encode(msg)
				assert.Nil(t, err)
			}
			w.Close()
		}()

		var status string
		var progressFirst *float64
		var progress *float64
		p := NewMockProgram(func(msg tea.Msg) {
			switch m := msg.(type) {
			case StatusMsg:
				status = string(m)
			case ProgressMsg:
				progress = m
				if progressFirst == nil {
					progressFirst = m
				}
			}
		})

		err := ProcessPullOutput(r, p)

		assert.NoError(t, err)
		assert.Equal(t, "Pulling from library/postgres...", status)
		assert.Equal(t, *progressFirst, 0.5)
		assert.Nil(t, progress)
	})
}

type MockProgram struct {
	handler func(tea.Msg)
	mu      sync.Mutex // Add mutex for thread safety
}

func NewMockProgram(handler func(tea.Msg)) *MockProgram {
	return &MockProgram{
		handler: handler,
	}
}

func (m *MockProgram) Send(msg tea.Msg) {
	if m.handler != nil {
		m.mu.Lock()
		m.handler(msg)
		m.mu.Unlock()
	}
}

func (m *MockProgram) Start() error {
	return nil
}

func (m *MockProgram) Quit() {}
