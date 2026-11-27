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

package attribution

import (
	"net/http"
)

// Transport stamps attribution headers on every request it sends. It exists so
// a client with many request sites (the sandbox data plane has seven) gets
// consistent headers from one place instead of repeating a call at each site.
//
// A zero Base means http.DefaultTransport.
type Transport struct {
	Base   http.RoundTripper
	Config Config
}

// RoundTrip implements http.RoundTripper. It clones the request before stamping
// headers because RoundTrip must not mutate the caller's request. The calling
// agent is read from the request context, so a data-plane client built once per
// process still attributes each hosted MCP session to the agent behind it.
func (t Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	clone := req.Clone(req.Context())
	t.Config.ApplyWithContext(req.Context(), clone)
	return base.RoundTrip(clone)
}

// WrapTransport returns a client whose transport stamps attribution headers.
// An existing client is copied rather than mutated so callers keep ownership of
// the value they passed in.
func WrapTransport(client *http.Client, cfg Config) *http.Client {
	if client == nil {
		client = &http.Client{}
	}
	wrapped := *client
	base := wrapped.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	wrapped.Transport = Transport{Base: base, Config: cfg}
	return &wrapped
}
