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
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// regionInputSchema returns the input schema a tool advertises for its `region`
// property, or nil when the tool takes no region.
func regionInputSchema(t *testing.T, toolName string) map[string]any {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "schema-test", Version: "1"}, nil)
	RegisterTools(server, Options{})

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "schema-test-client", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	result, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	for _, tool := range result.Tools {
		if tool.Name != toolName {
			continue
		}
		schema, ok := tool.InputSchema.(map[string]any)
		require.True(t, ok, "input schema for %s is not an object", toolName)
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			return nil
		}
		region, ok := properties["region"].(map[string]any)
		if !ok {
			return nil
		}
		return region
	}
	t.Fatalf("tool %q not registered", toolName)
	return nil
}

// Every tool that accepts a region must advertise the shared description, so a
// region rollout only has to change one constant.
func TestRegionFieldUsesSharedDescription(t *testing.T) {
	// One representative per group that exposes `region`.
	for _, name := range []string{
		"list_workspaces", "list_projects", "list_sandboxes", "kill_sandbox", "ai_gateway_chat",
	} {
		t.Run(name, func(t *testing.T) {
			region := regionInputSchema(t, name)
			require.NotNil(t, region, "%s should expose a region input", name)
			assert.Equal(t, regionFieldDescription, region["description"])
			assert.Equal(t, "string", region["type"])
		})
	}
}

// Every tool advertises `region`, including those whose input struct has no
// Region field: the value is read from the raw arguments, so the property has to
// be added to the schema.
func TestEveryToolAdvertisesRegion(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "schema-test", Version: "1"}, nil)
	RegisterTools(server, Options{})

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "schema-test-client", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	result, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	require.NotEmpty(t, result.Tools)

	for _, tool := range result.Tools {
		t.Run(tool.Name, func(t *testing.T) {
			schema, ok := tool.InputSchema.(map[string]any)
			require.True(t, ok, "input schema is not an object")
			properties, _ := schema["properties"].(map[string]any)
			region, ok := properties[regionFieldName].(map[string]any)
			require.True(t, ok, "tool does not advertise region")
			assert.Equal(t, "string", region["type"])
			assert.Equal(t, regionFieldDescription, region["description"])
		})
	}
}

// Region must stay optional in the schema: a session pinned to a region by the
// MCP URL does not need the caller to repeat it on every call.
func TestRegionIsNotRequiredInSchema(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "schema-test", Version: "1"}, nil)
	RegisterTools(server, Options{})

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "schema-test-client", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	result, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	for _, tool := range result.Tools {
		schema, _ := tool.InputSchema.(map[string]any)
		required, _ := schema["required"].([]any)
		for _, name := range required {
			assert.NotEqual(t, regionFieldName, name, "tool %s requires region", tool.Name)
		}
	}
}
