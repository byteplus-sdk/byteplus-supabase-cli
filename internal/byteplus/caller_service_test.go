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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Signin-issued STS carries an openapi scope bound to the ServiceCode declared
// at OAuth client registration, so every call must name that service.
func TestCallerServiceIsSentInJSONBody(t *testing.T) {
	var body map[string]any
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &body))
		_, _ = w.Write([]byte(`{"ResponseMetadata":{}}`))
	}))
	defer srv.Close()

	client := NewClient(Config{
		AccessKeyID:     "test-ak",
		SecretAccessKey: "test-sk",
		SessionToken:    "test-session",
		Region:          "ap-southeast-1",
		Endpoint:        srv.URL,
		CallerService:   "aidap",
	})
	_, err := client.DescribeComputes(context.Background(), "ws-1", "branch-1", "")
	require.NoError(t, err)
	assert.Equal(t, "aidap", body["callerService"])
	// Action/Version stay in the query string; only business parameters and the
	// injected callerService travel in the JSON body.
	assert.Contains(t, query, "Action=DescribeComputes")
}

// A locally logged-in CLI session is not scoped by a Signin ServiceCode, so the
// parameter must stay absent rather than being sent with an empty value.
func TestCallerServiceOmittedWhenUnset(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &body))
		_, _ = w.Write([]byte(`{"ResponseMetadata":{}}`))
	}))
	defer srv.Close()

	client := NewClient(Config{
		AccessKeyID:     "test-ak",
		SecretAccessKey: "test-sk",
		SessionToken:    "test-session",
		Region:          "ap-southeast-1",
		Endpoint:        srv.URL,
	})
	_, err := client.DescribeComputes(context.Background(), "ws-1", "branch-1", "")
	require.NoError(t, err)
	_, present := body["callerService"]
	assert.False(t, present)
}
