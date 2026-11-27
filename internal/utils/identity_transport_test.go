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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIdentityTransport_CapturesGotrueIdHeader(t *testing.T) {
	var captured string
	cb := func(id string) { captured = id }
	transport := &identityTransport{
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"X-Gotrue-Id": []string{"user-abc-123"}},
			}, nil
		}),
		onGotrueID: &cb,
	}
	req, _ := http.NewRequest("GET", "https://api.supabase.io/v1/projects", nil)
	resp, err := transport.RoundTrip(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "user-abc-123", captured)
}

func TestIdentityTransport_IgnoresWhenHeaderMissing(t *testing.T) {
	var captured string
	cb := func(id string) { captured = id }
	transport := &identityTransport{
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{},
			}, nil
		}),
		onGotrueID: &cb,
	}
	req, _ := http.NewRequest("GET", "https://api.supabase.io/v1/projects", nil)
	_, err := transport.RoundTrip(req)
	assert.NoError(t, err)
	assert.Empty(t, captured)
}

func TestIdentityTransport_NilCallbackDoesNotPanic(t *testing.T) {
	transport := &identityTransport{
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"X-Gotrue-Id": []string{"user-abc-123"}},
			}, nil
		}),
		onGotrueID: nil,
	}
	req, _ := http.NewRequest("GET", "https://api.supabase.io/v1/projects", nil)
	resp, err := transport.RoundTrip(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestIdentityTransport_NilFuncBehindPointerDoesNotPanic(t *testing.T) {
	var cb func(string) // nil func
	transport := &identityTransport{
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"X-Gotrue-Id": []string{"user-abc-123"}},
			}, nil
		}),
		onGotrueID: &cb,
	}
	req, _ := http.NewRequest("GET", "https://api.supabase.io/v1/projects", nil)
	resp, err := transport.RoundTrip(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestIdentityTransport_InnerTransportError(t *testing.T) {
	var captured string
	cb := func(id string) { captured = id }
	transport := &identityTransport{
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return nil, assert.AnError
		}),
		onGotrueID: &cb,
	}
	req, _ := http.NewRequest("GET", "https://api.supabase.io/v1/projects", nil)
	resp, err := transport.RoundTrip(req)
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Empty(t, captured)
}

// roundTripFunc is a test helper to create inline RoundTrippers.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
