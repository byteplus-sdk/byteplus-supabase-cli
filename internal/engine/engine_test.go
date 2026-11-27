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

package engine

import (
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFor(t *testing.T) {
	t.Run("dispatches Supabase to its provider", func(t *testing.T) {
		supabase, err := For(byteplus.EngineTypeSupabase)
		require.NoError(t, err)
		require.NotNil(t, supabase.Endpoint)
		assert.IsType(t, supabaseEndpointResolver{}, supabase.Endpoint)
		require.NotNil(t, supabase.Query)
		assert.IsType(t, supabaseQueryExecutor{}, supabase.Query)
	})

	t.Run("rejects PostgreSQL and unmanaged engines", func(t *testing.T) {
		_, err := For(byteplus.EngineTypePostgreSQL)
		assert.ErrorContains(t, err, "not supported")
		_, err = For("veDB_MySQL")
		assert.ErrorContains(t, err, "not supported")
	})
}

func TestUnsupported(t *testing.T) {
	t.Run("names the command and the engine", func(t *testing.T) {
		err := Unsupported("endpoints list", byteplus.EngineTypePostgreSQL)
		assert.ErrorContains(t, err, "endpoints list")
		assert.ErrorContains(t, err, "PostgreSQL")
	})

	t.Run("labels an untagged engine as unknown", func(t *testing.T) {
		err := Unsupported("endpoints list", "")
		assert.ErrorContains(t, err, "unknown")
	})
}
