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

	"github.com/stretchr/testify/require"
)

func TestStandaloneCommandFactoriesBuildIndependentTrees(t *testing.T) {
	ctx := ResolveRuntimeContext()

	factories := []struct {
		name string
		new  CommandFactory
	}{
		{"auth", newAuthCmd},
		{"branches", newBranchesCmd},
		{"postgres-config", newPostgresConfigCmd},
	}

	for _, factory := range factories {
		t.Run(factory.name, func(t *testing.T) {
			first := factory.new(ctx)
			second := factory.new(ctx)

			require.NotNil(t, first)
			require.NotNil(t, second)
			require.NotSame(t, first, second)
			require.NotEmpty(t, first.Name())
		})
	}
}

func TestStandaloneCommandFactoriesDoNotReuseChildCommands(t *testing.T) {
	ctx := ResolveRuntimeContext()

	first := newComputesCmd(ctx)
	second := newComputesCmd(ctx)

	require.NotSame(t, commandByPath(first, "list"), commandByPath(second, "list"))
}
