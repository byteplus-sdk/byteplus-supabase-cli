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
	"context"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/fstest"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestPromptYesNo(t *testing.T) {
	t.Cleanup(func() {
		AgentMode.Value = "auto"
		viper.Set("YES", false)
	})
	AgentMode.Value = "no"
	viper.Set("YES", false)

	t.Run("rejects non-interactive without yes", func(t *testing.T) {
		c := NewConsole()
		c.IsTTY = false
		// Run test
		val, err := c.PromptYesNo(context.Background(), "test", false)
		// Check error
		assert.ErrorContains(t, err, "confirmation required")
		assert.False(t, val)
	})

	t.Run("allows yes flag outside tty", func(t *testing.T) {
		viper.Set("YES", true)
		t.Cleanup(func() {
			viper.Set("YES", false)
		})
		c := NewConsole()
		c.IsTTY = false
		// Run test
		val, err := c.PromptYesNo(context.Background(), "test", false)
		// Check error
		assert.NoError(t, err)
		assert.True(t, val)
	})

	t.Run("rejects agent mode", func(t *testing.T) {
		AgentMode.Value = "yes"
		t.Cleanup(func() {
			AgentMode.Value = "no"
		})
		c := NewConsole()
		c.IsTTY = true
		// Run test
		val, err := c.PromptYesNo(context.Background(), "test", false)
		// Check error
		assert.ErrorContains(t, err, "confirmation required")
		assert.False(t, val)
	})

	t.Run("parses tty stdin", func(t *testing.T) {
		t.Cleanup(fstest.MockStdin(t, "y"))
		c := NewConsole()
		c.IsTTY = true
		// Run test
		val, err := c.PromptYesNo(context.Background(), "test", false)
		// Check error
		assert.NoError(t, err)
		assert.True(t, val)
	})
}

func TestPromptText(t *testing.T) {
	t.Run("defaults on timeout", func(t *testing.T) {
		t.Cleanup(fstest.MockStdin(t, ""))
		c := NewConsole()
		// Run test
		val, err := c.PromptText(context.Background(), "test")
		// Check error
		assert.NoError(t, err)
		assert.Empty(t, val)
	})

	t.Run("throws error on cancel", func(t *testing.T) {
		c := NewConsole()
		// Setup cancelled context
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		// Run test
		val, err := c.PromptText(ctx, "test")
		// Check error
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, val)
	})
}
