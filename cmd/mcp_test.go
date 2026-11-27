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

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseBoolEnv(t *testing.T) {
	for _, v := range []string{"1", "true", "TRUE", "yes", "on", " On "} {
		assert.True(t, parseBoolEnv(v), v)
	}
	for _, v := range []string{"", "0", "false", "no", "off", "x"} {
		assert.False(t, parseBoolEnv(v), v)
	}
}

func TestSplitCSV(t *testing.T) {
	assert.Nil(t, splitCSV(""))
	assert.Nil(t, splitCSV("   "))
	assert.Equal(t, []string{"a", "b", "c"}, splitCSV("a,b,c"))
	// Per-item trimming/dedup is handled downstream by policy.
	assert.Equal(t, []string{"a", " b"}, splitCSV("a, b"))
}

func TestResolveFlagPrecedence(t *testing.T) {
	// flag set → flag wins, env ignored.
	assert.True(t, resolveBoolFlag(true, true, "off"))
	assert.Equal(t, "fromflag", resolveStringFlag(true, "fromflag", "fromenv"))
	assert.Equal(t, []string{"a"}, resolveSliceFlag(true, []string{"a"}, "x,y"))

	// flag unset → env fallback.
	assert.True(t, resolveBoolFlag(false, false, "true"))
	assert.Equal(t, "fromenv", resolveStringFlag(false, "", "  fromenv  "))
	assert.Equal(t, []string{"x", "y"}, resolveSliceFlag(false, nil, "x,y"))

	// flag unset, env empty → zero value.
	assert.False(t, resolveBoolFlag(false, false, ""))
	assert.Equal(t, "", resolveStringFlag(false, "", ""))
	assert.Nil(t, resolveSliceFlag(false, nil, ""))
}
