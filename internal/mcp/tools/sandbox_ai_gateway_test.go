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

package tools

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Sandbox and AI Gateway tools must be visible by default, like every other
// group, and hidden when features is narrowed to something else.
func TestSandboxAndAIGatewayToolsExposedByDefault(t *testing.T) {
	sandboxNames := specNames(sandboxTools())
	aiGatewayNames := specNames(aiGatewayTools())
	require.NotEmpty(t, sandboxNames)
	require.NotEmpty(t, aiGatewayNames)

	def := listToolNames(t, connect(t, Options{}))
	for _, name := range append(append([]string{}, sandboxNames...), aiGatewayNames...) {
		assert.True(t, def[name], "%s must be exposed by default", name)
	}

	narrowed := listToolNames(t, connect(t, Options{Features: []string{featureDatabase}}))
	for _, name := range append(append([]string{}, sandboxNames...), aiGatewayNames...) {
		assert.False(t, narrowed[name], "%s must be hidden when features is narrowed", name)
	}
}

// An MCP tool call carries text, so binary upload/download stays CLI-only. This
// guards against someone adding a file-transfer tool without a text contract.
func TestSandboxToolsExposeNoBinaryTransfer(t *testing.T) {
	for _, name := range specNames(sandboxTools()) {
		assert.NotContains(t, name, "upload", "sandbox tools must not upload files")
		assert.NotContains(t, name, "download", "sandbox tools must not download files")
	}
}

// Read-only mode must hide every mutating sandbox and AI Gateway tool.
func TestSandboxAndAIGatewayRespectReadOnly(t *testing.T) {
	visible := listToolNames(t, connect(t, Options{ReadOnly: true}))
	for _, spec := range append(append([]toolSpec{}, sandboxTools()...), aiGatewayTools()...) {
		if spec.meta.mutating {
			assert.False(t, visible[spec.meta.name],
				"%s is mutating and must be hidden in read-only mode", spec.meta.name)
		}
	}
}

func specNames(specs []toolSpec) []string {
	names := make([]string, 0, len(specs))
	for _, spec := range specs {
		names = append(names, spec.meta.name)
	}
	return names
}

// Every new tool must be resolvable by disabled-tools, which is how callers turn
// off an individual operation.
func TestSandboxAndAIGatewayToolsCanBeDisabled(t *testing.T) {
	for _, name := range append(specNames(sandboxTools()), specNames(aiGatewayTools())...) {
		visible := listToolNames(t, connect(t, Options{DisabledTools: []string{name}}))
		assert.False(t, visible[name], "%s must be removable via disabled-tools", name)
	}
}
