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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/bytepluserr"
	"github.com/stretchr/testify/require"
)

// A failing tool call happens after the OAuth/STS hop, so the AIDAP request id
// must be recorded here; otherwise the failure has no upstream correlation id.
func TestLogToolFailureRecordsUpstreamRequestID(t *testing.T) {
	var output bytes.Buffer
	ctx := withRequestLogContext(context.Background(), slog.New(slog.NewJSONHandler(&output, nil)))

	logToolFailure(ctx, "list_workspaces", fakeRequestFailure{
		requestID: "20261104123456ABCDEF", code: "AccessDenied", message: "no permission",
	})

	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	require.Equal(t, "tools", record["component"])
	require.Equal(t, "error", record["status"])
	details, ok := record["details"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "20261104123456ABCDEF", details["upstream_request_id"])
	require.Equal(t, "AccessDenied", details["error_code"])
	require.Equal(t, "403", details["status_code"])
	require.Equal(t, "list_workspaces", details["tool"])
}

// An error without BytePlus details still logs, just without an upstream id.
func TestLogToolFailureWithoutUpstreamID(t *testing.T) {
	var output bytes.Buffer
	ctx := withRequestLogContext(context.Background(), slog.New(slog.NewJSONHandler(&output, nil)))

	logToolFailure(ctx, "get_workspace", errors.New("plain failure"))

	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	details, ok := record["details"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "tool_execution_failed", details["error_category"])
	require.NotContains(t, details, "upstream_request_id")
}

// fakeRequestFailure satisfies the SDK's RequestFailure interface.
type fakeRequestFailure struct {
	requestID string
	code      string
	message   string
}

func (e fakeRequestFailure) Error() string  { return e.code + ": " + e.message }
func (e fakeRequestFailure) Code() string   { return e.code }
func (e fakeRequestFailure) Message() string { return e.message }
func (e fakeRequestFailure) OrigErr() error { return nil }
func (e fakeRequestFailure) StatusCode() int { return 403 }
func (e fakeRequestFailure) RequestID() string { return e.requestID }

var _ bytepluserr.RequestFailure = fakeRequestFailure{}
