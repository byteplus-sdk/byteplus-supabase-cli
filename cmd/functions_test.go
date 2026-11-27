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

func TestFunctionsCommandTreeDefinesExpectedChildren(t *testing.T) {
	command := newFunctionsCmd(ResolveRuntimeContext())

	require.Equal(t, "functions", command.Name())
	for _, name := range []string{"list", "delete", "deploy", "download", "new"} {
		require.NotNil(t, commandByPath(command, name), "functions %s should be registered", name)
	}
	require.Nil(t, commandByPath(command, "serve"))
}

func TestFunctionsCommandFactoryBuildsIndependentTrees(t *testing.T) {
	first := newFunctionsCmd(ResolveRuntimeContext())
	second := newFunctionsCmd(ResolveRuntimeContext())

	require.NotSame(t, first, second)
	require.NotSame(t, commandByPath(first, "list"), commandByPath(second, "list"))
}

func TestFunctionsCommandsDeclareExpectedCapabilities(t *testing.T) {
	command := newFunctionsCmd(ResolveRuntimeContext())

	require.Equal(t, PlaneData, command.Annotations[annotationPlane])
	require.Equal(t, MutationReadOnly, commandByPath(command, "list").Annotations[annotationMutation])
	require.Equal(t, MutationDestructive, commandByPath(command, "delete").Annotations[annotationMutation])
	require.Equal(t, MutationReversible, commandByPath(command, "deploy").Annotations[annotationMutation])
	require.Equal(t, PlaneLocal, commandByPath(command, "new").Annotations[annotationPlane])
	require.Equal(t, "required", commandByPath(command, "list").Annotations[annotationResourceWorkspace])
	require.Equal(t, "optional", commandByPath(command, "list").Annotations[annotationResourceBranch])
}
