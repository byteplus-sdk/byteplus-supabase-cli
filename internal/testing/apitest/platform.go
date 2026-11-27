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

package apitest

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func RandomAccessToken(t *testing.T) []byte {
	data := make([]byte, 20)
	_, err := rand.Read(data)
	require.NoError(t, err)
	token := make([]byte, 44)
	copy(token, "sbp_")
	hex.Encode(token[4:], data)
	return token
}

const letters = "abcdefghijklmnopqrstuvwxyz"

func RandomProjectRef() string {
	data := make([]byte, 20)
	_, err := rand.Read(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	for i := range data {
		n := int(data[i]) % len(letters)
		data[i] = letters[n]
	}
	return string(data)
}

func AssertRequestsDone(t *testing.T) {
	assert.False(t, gock.HasUnmatchedRequest())
	for _, r := range gock.GetUnmatchedRequests() {
		fmt.Fprintln(os.Stderr, "Unmatched:", r.Method, r.URL.Path)
	}
	assert.True(t, gock.IsDone())
	for _, p := range gock.Pending() {
		fmt.Fprintln(os.Stderr, "Pending:", p.Request().Method, p.Request().URLStruct.Path)
	}
}

func MockPlatformAPI(t *testing.T) func() {
	// Setup valid access token
	token := RandomAccessToken(t)
	t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))
	teardown := func() {
		AssertRequestsDone(t)
		gock.OffAll()
	}
	return teardown
}
