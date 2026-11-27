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
	"encoding/json"
	"reflect"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hostedRequestContext stands in for a Remote MCP call: STS credentials that
// carry no region.
func hostedRequestContext() context.Context {
	return common.WithRequestCredentials(context.Background(), common.RequestCredentials{
		AccessKeyID: "ak", SecretAccessKey: "sk", SessionToken: "sts",
	})
}

// probeInput mirrors the shape most tool inputs have: no Region field of its own.
type probeInput struct {
	SQL string `json:"sql"`
}

// probeRegionTool registers a tool with probeInput and reports the region the
// dispatcher resolved for the call. hosted controls whether the server-side
// context looks like a Remote MCP request (STS credentials, no region) or a
// local/CLI one.
func probeRegionTool(t *testing.T, opts Options, hosted bool) func(map[string]any) (string, error) {
	t.Helper()
	schema, err := inputSchemaFor(reflect.TypeFor[probeInput]())
	require.NoError(t, err)

	server := mcp.NewServer(&mcp.Implementation{Name: "region-probe", Version: "1"}, nil)
	if hosted {
		// The hosted transport injects STS credentials before the MCP handler runs;
		// the client-side context never reaches the server.
		server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				return next(hostedRequestContext(), method, req)
			}
		})
	}
	p := newPolicy(opts)
	mcp.AddTool(server, &mcp.Tool{
		Name: "probe", Description: "probe", InputSchema: schema,
	}, func(ctx context.Context, req *mcp.CallToolRequest, in probeInput) (*mcp.CallToolResult, any, error) {
		ctx = withToolRegion(ctx, in)
		if toolRegion(ctx) == "" && req != nil && req.Params != nil {
			ctx = withRegionValue(ctx, regionArgument(req.Params.Arguments))
		}
		// Mirror readClient: the session boundary is enforced before resolution.
		if err := p.checkRegion(ctx); err != nil {
			return nil, nil, err
		}
		region, err := p.resolveRegion(ctx, "")
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: region}}}, nil, nil
	})

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "probe-client", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	return func(args map[string]any) (string, error) {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "probe", Arguments: args})
		if err != nil {
			return "", err
		}
		if result.IsError {
			var text string
			for _, content := range result.Content {
				if typed, ok := content.(*mcp.TextContent); ok {
					text += typed.Text
				}
			}
			return "", &toolError{text}
		}
		for _, content := range result.Content {
			if typed, ok := content.(*mcp.TextContent); ok {
				return typed.Text, nil
			}
		}
		return "", nil
	}
}

type toolError struct{ text string }

func (e *toolError) Error() string { return e.text }

// A tool whose input struct lacks a Region field still picks the region up from
// the raw call arguments: that is what lets the whole catalog accept `region`
// without editing every input struct.
func TestRegionArgumentReachesDispatch(t *testing.T) {
	call := probeRegionTool(t, Options{}, true)

	region, err := call(map[string]any{"sql": "select 1", "region": "cn-beijing"})
	require.NoError(t, err)
	assert.Equal(t, "cn-beijing", region)
}

// Without a region anywhere, a hosted call is rejected rather than defaulted.
func TestHostedCallWithoutRegionFails(t *testing.T) {
	call := probeRegionTool(t, Options{}, true)

	_, err := call(map[string]any{"sql": "select 1"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "region is required")
}

// A region pinned by the MCP URL wins, and a conflicting per-call region is
// rejected instead of being silently ignored.
func TestURLRegionPinsTheSession(t *testing.T) {
	call := probeRegionTool(t, Options{Region: "ap-southeast-1"}, true)

	region, err := call(map[string]any{"sql": "select 1"})
	require.NoError(t, err)
	assert.Equal(t, "ap-southeast-1", region)

	_, err = call(map[string]any{"sql": "select 1", "region": "cn-beijing"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "outside this session's scope")
}

// The CLI and the local stdio server keep the default: their credentials are the
// user's own, so an omitted region is not an error.
func TestLocalCallWithoutRegionKeepsDefault(t *testing.T) {
	call := probeRegionTool(t, Options{}, false)

	region, err := call(map[string]any{"sql": "select 1"})
	require.NoError(t, err)
	assert.Equal(t, "ap-southeast-1", region)
}

// regionArgument must not be confused by unrelated arguments or malformed JSON.
func TestRegionArgumentParsing(t *testing.T) {
	assert.Equal(t, "", regionArgument(nil))
	assert.Equal(t, "", regionArgument(json.RawMessage(`{}`)))
	assert.Equal(t, "", regionArgument(json.RawMessage(`not json`)))
	assert.Equal(t, "cn-beijing", regionArgument(json.RawMessage(`{"region":"cn-beijing"}`)))
}
