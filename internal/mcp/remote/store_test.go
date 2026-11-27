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
	"time"

	"github.com/stretchr/testify/require"
)

func TestMemoryRefreshTokenIsSingleUse(t *testing.T) {
	store := NewMemoryStore()
	token := &Token{AccessToken: "access", ClientID: "client", ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, store.SaveToken(context.Background(), token, "refresh", token.ExpiresAt))
	_, ok, err := store.ConsumeRefresh(context.Background(), "refresh", "client")
	require.NoError(t, err)
	require.True(t, ok)
	_, ok, err = store.ConsumeRefresh(context.Background(), "refresh", "client")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestMemoryRefreshTokenClientMismatchDoesNotConsume(t *testing.T) {
	store := NewMemoryStore()
	token := &Token{AccessToken: "access", ClientID: "client", ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, store.SaveToken(context.Background(), token, "refresh", token.ExpiresAt))
	_, ok, err := store.ConsumeRefresh(context.Background(), "refresh", "other-client")
	require.NoError(t, err)
	require.False(t, ok)
	_, ok, err = store.ConsumeRefresh(context.Background(), "refresh", "client")
	require.NoError(t, err)
	require.True(t, ok)
}
