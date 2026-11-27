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

package byteplus

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-errors/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gatewayError produces the control-plane error shape the CLI actually sees: a
// ByteAIDAP SDK error carrying the gateway's JSON body. It is built from a real
// response because the SDK's error type has unexported fields and no
// constructor.
func gatewayError(t *testing.T, status int, body string) error {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	_, err := newTestClient(t, srv).ListWorkspaces(context.Background(), ListWorkspacesParams{ProjectName: "aidap_demo"})
	require.Error(t, err)
	return err
}

func TestRequestIDFromErr(t *testing.T) {
	sdkErr := gatewayError(t, http.StatusBadRequest,
		`{"ResponseMetadata":{"RequestId":"req-sdk-123","Error":{"Code":"InvalidParameter","Message":"workspace not found"}}}`)

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"data plane StatusError", &StatusError{StatusCode: 500, RequestID: "req-gw-1"}, "req-gw-1"},
		{"wrapped StatusError", errors.Errorf("query failed: %w", &StatusError{RequestID: "req-gw-2"}), "req-gw-2"},
		{"control plane gateway error", sdkErr, "req-sdk-123"},
		{"wrapped gateway error", errors.Errorf("failed to call ByteAIDAP X: %w", sdkErr), "req-sdk-123"},
		{"no request id", errors.New("validation: sql is required"), ""},
		{"StatusError without id", &StatusError{StatusCode: 404}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, RequestIDFromErr(tt.err))
		})
	}
}

func TestRequestIDFromHeader(t *testing.T) {
	assert.Equal(t, "", requestIDFromHeader(http.Header{}))

	h := http.Header{}
	h.Set("X-Request-Id", "kong-1")
	assert.Equal(t, "kong-1", requestIDFromHeader(h))

	// X-Tt-Logid takes priority over the gateway headers.
	h.Set("X-Tt-Logid", "logid-1")
	assert.Equal(t, "logid-1", requestIDFromHeader(h))
}

func TestBytePlusErrorDetailsFromErr(t *testing.T) {
	sdkErr := gatewayError(t, http.StatusBadRequest,
		`{"ResponseMetadata":{"RequestId":"req-sdk-123","Error":{"Code":"InvalidParameter","Message":"workspace not found"}}}`)
	noRequestIDErr := gatewayError(t, http.StatusBadRequest,
		`{"ResponseMetadata":{"Error":{"Code":"InvalidParameter","Message":"bad input"}}}`)

	tests := []struct {
		name string
		err  error
		want ErrorDetails
	}{
		{
			name: "control plane gateway failure",
			err:  errors.Errorf("failed to call ByteAIDAP X: %w", sdkErr),
			want: ErrorDetails{
				RequestID:  "req-sdk-123",
				StatusCode: "400",
				ErrorCode:  "InvalidParameter",
				Message:    "workspace not found",
			},
		},
		{
			name: "data plane status error",
			err:  errors.Errorf("query failed: %w", &StatusError{StatusCode: http.StatusInternalServerError, RequestID: "req-gw-1"}),
			want: ErrorDetails{
				RequestID:  "req-gw-1",
				StatusCode: "500",
			},
		},
		{
			name: "gateway error without request id",
			err:  errors.Errorf("validation failed: %w", noRequestIDErr),
			want: ErrorDetails{
				StatusCode: "400",
				ErrorCode:  "InvalidParameter",
				Message:    "bad input",
			},
		},
		{
			name: "no byteplus details",
			err:  errors.New("plain error"),
			want: ErrorDetails{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, BytePlusErrorDetailsFromErr(tt.err))
		})
	}
}

func TestSanitizeGatewayMessage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{
			name: "plain message passes through",
			in:   "workspace not found",
			want: "workspace not found",
		},
		{
			name: "trims trailing whitespace only",
			in:   "invalid parameter   \t\n",
			want: "invalid parameter",
		},
		{
			// The real 403 shape: keep the actionable guidance, drop the raw
			// IAM permission-check dump and its trailing comma/whitespace.
			name: "drops iam permission-check dump",
			in:   `该用户: (gongna.io) 无资源权限, 请在开放平台（ByteAIDAP:2025-10-01）组件下发起资源权限申请, request method:POST, path: /action/, match api path: DescribeWorkspaces, iam error: iam check permission response body: {"error_code":0,"data":{"result":false}}   `,
			want: "该用户: (gongna.io) 无资源权限, 请在开放平台（ByteAIDAP:2025-10-01）组件下发起资源权限申请, request method:POST, path: /action/, match api path: DescribeWorkspaces",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, sanitizeGatewayMessage(tt.in))
		})
	}
}
