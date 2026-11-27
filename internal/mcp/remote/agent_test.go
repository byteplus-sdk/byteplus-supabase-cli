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

package remote

import (
	"context"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/attribution"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
)

func TestAgentTokenFormatsNameAndVersion(t *testing.T) {
	cases := []struct {
		name string
		info *mcp.Implementation
		want string
	}{
		{"name and version", &mcp.Implementation{Name: "Trae", Version: "1.0.0"}, "Trae/1.0.0"},
		{"name only", &mcp.Implementation{Name: "Trae"}, "Trae"},
		{"blank version", &mcp.Implementation{Name: "Trae", Version: "  "}, "Trae"},
		{"trims whitespace", &mcp.Implementation{Name: "  Trae  ", Version: " 1.0.0 "}, "Trae/1.0.0"},
		{"missing clientInfo", nil, ""},
		{"blank name", &mcp.Implementation{Version: "1.0.0"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, agentToken(tc.info))
		})
	}
}

// A session that has not completed initialize must not be attributed to any
// agent, otherwise unattributed traffic would be mislabelled.
func TestAgentFromSessionWithoutInitialize(t *testing.T) {
	assert.Empty(t, agentFromSession(&mcp.ServerSession{}))
}

func TestAgentAttributionMiddlewareLeavesContextWithoutAgent(t *testing.T) {
	middleware := agentAttributionMiddleware()
	var captured string
	handler := middleware(func(ctx context.Context, _ string, _ mcp.Request) (mcp.Result, error) {
		captured = attribution.AgentFromContext(ctx)
		return nil, nil
	})
	_, err := handler(context.Background(), "tools/call", serverRequestWithSession(&mcp.ServerSession{}))
	assert.NoError(t, err)
	assert.Empty(t, captured)
}

// serverRequestWithSession builds a request carrying the given session, the way
// the SDK hands one to receiving middleware.
func serverRequestWithSession(session *mcp.ServerSession) mcp.Request {
	return &mcp.ServerRequest[*mcp.CallToolParamsRaw]{Session: session, Params: &mcp.CallToolParamsRaw{Name: "health_check"}}
}
