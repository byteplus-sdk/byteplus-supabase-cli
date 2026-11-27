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

func TestStorageFactoryBuildsIndependentTrees(t *testing.T) {
	first := newStorageCmd(ResolveRuntimeContext())
	second := newStorageCmd(ResolveRuntimeContext())

	require.NotSame(t, first, second)
	require.NotSame(t, first.Commands()[0], second.Commands()[0])
	require.Equal(t, "storage", first.Name())
	require.NotNil(t, commandByPath(first, "buckets", "list"))
	require.NotNil(t, commandByPath(first, "cp"))
}

func TestStorageCommandsDeclareExpectedCapabilities(t *testing.T) {
	command := newStorageCmd(ResolveRuntimeContext())

	require.Equal(t, PlaneData, command.Annotations[annotationPlane])
	require.Equal(t, MutationReadOnly, commandByPath(command, "ls").Annotations[annotationMutation])
	require.Equal(t, MutationReversible, commandByPath(command, "cp").Annotations[annotationMutation])
	require.Equal(t, MutationWriteCapable, commandByPath(command, "rm").Annotations[annotationMutation])
	require.Equal(t, MutationDestructive, commandByPath(command, "buckets", "delete").Annotations[annotationMutation])
	require.Equal(t, "true", commandByPath(command, "buckets", "delete").Annotations[annotationRequiresConfirmation])
	require.Equal(t, "required", commandByPath(command, "ls").Annotations[annotationResourceWorkspace])
	require.Equal(t, "optional", commandByPath(command, "ls").Annotations[annotationResourceBranch])
}
