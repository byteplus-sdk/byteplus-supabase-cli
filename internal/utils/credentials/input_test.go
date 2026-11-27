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

package credentials

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPromptMasked(t *testing.T) {
	t.Run("reads from piped stdin", func(t *testing.T) {
		// Setup token
		r, w, err := os.Pipe()
		require.NoError(t, err)
		_, err = w.WriteString("token")
		require.NoError(t, err)
		require.NoError(t, w.Close())
		// Run test
		input := PromptMasked(r)
		// Check error
		assert.Equal(t, "token", input)
	})

	t.Run("empty string on closed pipe", func(t *testing.T) {
		// Setup empty stdin
		r, _, err := os.Pipe()
		require.NoError(t, err)
		require.NoError(t, r.Close())
		// Run test
		input := PromptMasked(r)
		// Check error
		assert.Empty(t, input)
	})
}
