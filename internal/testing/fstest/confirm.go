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

package fstest

import (
	"testing"

	"github.com/spf13/viper"
)

// MockConfirm answers yes to confirmation prompts for the duration of the test.
//
// utils.Console.PromptYesNo refuses outright when stdin is not a terminal or
// when the CLI is driven by an agent, before it ever reads an answer — so
// feeding "y" through MockStdin cannot confirm anything: a test's stdin is a
// pipe, never a TTY. A test that exercises a confirmed path says so with this
// instead, which is the same thing `--yes` does on the command line.
func MockConfirm(t *testing.T) {
	t.Helper()
	previous := viper.Get("YES")
	viper.Set("YES", true)
	t.Cleanup(func() { viper.Set("YES", previous) })
}
