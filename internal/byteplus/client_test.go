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
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTransportUsesManagementTLSHandshakeTimeout(t *testing.T) {
	transport, ok := newTransport().(*http.Transport)
	if !ok {
		t.Fatalf("newTransport() returned %T, want *http.Transport", newTransport())
	}
	if transport.TLSHandshakeTimeout != 15*time.Second {
		t.Fatalf("TLSHandshakeTimeout = %s, want 15s", transport.TLSHandshakeTimeout)
	}
}

func TestNewClientBuildsOfficialAIDAPSession(t *testing.T) {
	client := NewClient(Config{
		AccessKeyID:     "test-ak",
		SecretAccessKey: "test-sk",
		SessionToken:    "test-session",
		Region:          "ap-southeast-1",
	})

	assert.NotNil(t, client.session)
	assert.NotNil(t, client.aidap)
}

func TestIAMClientDoesNotReuseAIDAPEndpoint(t *testing.T) {
	client := NewClient(Config{
		AccessKeyID:     "test-ak",
		SecretAccessKey: "test-sk",
		Region:          "ap-southeast-1",
		Endpoint:        "https://aidap-gateway.example.test",
	})

	assert.Equal(t, "https://aidap-gateway.example.test", client.aidap.ClientInfo.Endpoint)
	assert.Equal(t, "https://iam.byteplusapi.com", client.iam.ClientInfo.Endpoint)
}

func TestIAMClientUsesExplicitIAMEndpoint(t *testing.T) {
	client := NewClient(Config{
		AccessKeyID:     "test-ak",
		SecretAccessKey: "test-sk",
		Region:          "offline-region",
		Endpoint:        "https://aidap-gateway.example.test",
		IAMEndpoint:     "https://iam-gateway.example.test",
	})

	assert.Equal(t, "https://aidap-gateway.example.test", client.aidap.ClientInfo.Endpoint)
	assert.Equal(t, "https://iam-gateway.example.test", client.iam.ClientInfo.Endpoint)
}
