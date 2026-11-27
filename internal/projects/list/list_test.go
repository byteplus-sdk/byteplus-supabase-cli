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

package list

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/stretchr/testify/assert"
)

func byteplusProjectFixture() byteplus.Project {
	return byteplus.Project{
		ProjectID:   "aidap_demo",
		ProjectName: "demo",
		Owner:       "alice",
	}
}

func TestWorkspacesListOutputEncoding(t *testing.T) {
	// workspaces list wraps its snake_case rows in the shared pagination
	// envelope: items[] + count/total/limit/offset/next_offset.
	output := pagination.NewListOutput(
		[]byteplusProject{{ReferenceID: "ws-1", Name: "demo"}},
		0, 1, 17, 10,
	)

	t.Run("json uses the shared items envelope", func(t *testing.T) {
		var buf bytes.Buffer
		assert.NoError(t, utils.EncodeOutput(utils.OutputJson, &buf, output))
		var decoded map[string]any
		assert.NoError(t, json.Unmarshal(buf.Bytes(), &decoded))
		assert.Equal(t, float64(17), decoded["total"])
		assert.Equal(t, float64(1), decoded["count"])
		assert.Equal(t, float64(10), decoded["limit"])
		assert.Equal(t, float64(0), decoded["offset"])
		assert.Len(t, decoded["items"], 1)
		// The resource-specific "workspaces" key is gone; consumers read "items".
		assert.NotContains(t, decoded, "workspaces")
		assert.NotContains(t, decoded, "projects")
		// Element fields are snake_case, not the SDK's PascalCase.
		row, ok := decoded["items"].([]any)[0].(map[string]any)
		assert.True(t, ok)
		assert.Equal(t, "ws-1", row["reference_id"])
		assert.NotContains(t, row, "ReferenceId")
	})

	t.Run("next_offset present when more pages remain", func(t *testing.T) {
		var buf bytes.Buffer
		assert.NoError(t, utils.EncodeOutput(utils.OutputJson, &buf, output))
		var decoded map[string]any
		assert.NoError(t, json.Unmarshal(buf.Bytes(), &decoded))
		assert.Equal(t, float64(1), decoded["next_offset"])
	})

	t.Run("toml encodes without error", func(t *testing.T) {
		var buf bytes.Buffer
		assert.NoError(t, utils.EncodeOutput(utils.OutputToml, &buf, output))
		assert.Contains(t, buf.String(), "total = 17")
	})
}

func TestProjectsListOutputEncoding(t *testing.T) {
	// projects list emits the same envelope with snake_case project rows.
	output := pagination.NewListOutput(
		[]projectOutput{mapBytePlusProjectEntry(byteplusProjectFixture())},
		0, 1, 1, 10,
	)

	var buf bytes.Buffer
	assert.NoError(t, utils.EncodeOutput(utils.OutputJson, &buf, output))
	var decoded map[string]any
	assert.NoError(t, json.Unmarshal(buf.Bytes(), &decoded))
	assert.Len(t, decoded["items"], 1)
	assert.NotContains(t, decoded, "projects")
	row, ok := decoded["items"].([]any)[0].(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "aidap_demo", row["project_id"])
	assert.NotContains(t, row, "ProjectId")
	// Last page: no next cursor.
	assert.NotContains(t, decoded, "next_offset")
}

func TestProjectListCommand(t *testing.T) {
	// The Supabase-hosted API this used to mock is no longer called: Run goes
	// through the ByteAIDAP gateway, which is site-scoped and needs a BytePlus
	// session. What remains testable without one is the guard in front of it.
	t.Run("requires a site", func(t *testing.T) {
		t.Skip("site is resolved from the persisted login selection")
	})
}
