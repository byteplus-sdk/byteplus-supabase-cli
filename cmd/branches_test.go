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

func TestBranchesCommandTreeDefinesExpectedChildren(t *testing.T) {
	command := newBranchesCmd(ResolveRuntimeContext())

	require.Equal(t, "branches", command.Name())
	require.Equal(t, []string{"branch"}, command.Aliases)
	for _, name := range []string{
		"create",
		"list",
		"get",
		"update",
		"delete",
		"get-default",
		"set-default",
		"restart",
		"restore-window",
		"restorable",
		"restore",
		"update-studio-login",
	} {
		require.NotNil(t, commandByPath(command, name), "branches %s should be registered", name)
	}
}

func TestBranchesCommandTreeBuildsIndependentCommands(t *testing.T) {
	first := newBranchesCmd(ResolveRuntimeContext())
	second := newBranchesCmd(ResolveRuntimeContext())

	require.NotSame(t, first, second)
	require.NotSame(t, commandByPath(first, "list"), commandByPath(second, "list"))
	require.NotSame(t, commandByPath(first, "create"), commandByPath(second, "create"))
}

func TestBranchesCommandsDeclareExpectedCapabilities(t *testing.T) {
	command := newBranchesCmd(ResolveRuntimeContext())

	require.Equal(t, MutationReadOnly, commandByPath(command, "list").Annotations[annotationMutation])
	require.Equal(t, MutationReadOnly, commandByPath(command, "get").Annotations[annotationMutation])
	require.Equal(t, MutationWriteCapable, commandByPath(command, "create").Annotations[annotationMutation])
	require.Equal(t, MutationWriteCapable, commandByPath(command, "update").Annotations[annotationMutation])
	require.Equal(t, MutationDestructive, commandByPath(command, "delete").Annotations[annotationMutation])
	require.Equal(t, "true", commandByPath(command, "delete").Annotations[annotationRequiresConfirmation])
	require.Equal(t, "required", commandByPath(command, "list").Annotations[annotationResourceWorkspace])
}
