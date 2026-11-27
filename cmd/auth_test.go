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

func TestAuthCommandTreeDefinesExpectedChildren(t *testing.T) {
	command := newAuthCmd(ResolveRuntimeContext())

	require.Equal(t, "auth", command.Name())
	require.Equal(t, []string{"tp"}, commandByPath(command, "third-party").Aliases)
	for _, path := range [][]string{
		{"config", "get"},
		{"config", "set"},
		{"hooks", "get"},
		{"hooks", "set"},
		{"third-party", "list"},
		{"third-party", "add"},
		{"third-party", "remove"},
		{"third-party", "sync"},
	} {
		require.NotNil(t, commandByPath(command, path...), "auth %v should be registered", path)
	}
}

func TestAuthCommandFactoryBuildsIndependentTrees(t *testing.T) {
	first := newAuthCmd(ResolveRuntimeContext())
	second := newAuthCmd(ResolveRuntimeContext())

	require.NotSame(t, first, second)
	require.NotSame(t, commandByPath(first, "config", "get"), commandByPath(second, "config", "get"))
}

func TestAuthCommandsDeclareExpectedCapabilities(t *testing.T) {
	command := newAuthCmd(ResolveRuntimeContext())

	require.Equal(t, PlaneData, command.Annotations[annotationPlane])
	require.Equal(t, MutationReadOnly, commandByPath(command, "config", "get").Annotations[annotationMutation])
	require.Equal(t, MutationReversible, commandByPath(command, "config", "set").Annotations[annotationMutation])
	require.Equal(t, MutationDestructive, commandByPath(command, "third-party", "remove").Annotations[annotationMutation])
	require.Equal(t, "true", commandByPath(command, "third-party", "remove").Annotations[annotationRequiresConfirmation])
	require.Equal(t, "required", commandByPath(command, "config", "get").Annotations[annotationResourceWorkspace])
	require.Equal(t, "optional", commandByPath(command, "config", "get").Annotations[annotationResourceBranch])
}
