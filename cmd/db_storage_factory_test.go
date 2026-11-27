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

func TestDBFactoryBuildsIndependentTrees(t *testing.T) {
	first := newDBCmd(ResolveRuntimeContext())
	second := newDBCmd(ResolveRuntimeContext())

	require.NotSame(t, first, second)
	require.Equal(t, "db", first.Name())
	require.NotNil(t, commandByPath(first, "query"))
	require.NotNil(t, commandByPath(first, "advisors"))
}

func TestDBFactoryDoesNotDuplicateCommands(t *testing.T) {
	db := newDBCmd(ResolveRuntimeContext())
	expected := []string{
		"accounts",
		"advisors",
		"api-config",
		"connection-string",
		"databases",
		"query",
	}

	require.Len(t, db.Commands(), len(expected))
	for _, name := range expected {
		matches := 0
		for _, command := range db.Commands() {
			if command.Name() == name {
				matches++
			}
		}
		require.Equal(t, 1, matches, "command %q should be registered once", name)
	}
}

func TestDBCommandsDeclareExpectedCapabilities(t *testing.T) {
	db := newDBCmd(ResolveRuntimeContext())

	require.Equal(t, PlaneData, db.Annotations[annotationPlane])
	require.Equal(t, MutationReadOnly, commandByPath(db, "advisors").Annotations[annotationMutation])
	require.Equal(t, MutationWriteCapable, commandByPath(db, "query").Annotations[annotationMutation])
	require.Equal(t, MutationDestructive, commandByPath(db, "accounts", "delete").Annotations[annotationMutation])
	require.Equal(t, MutationReversible, commandByPath(db, "api-config", "set").Annotations[annotationMutation])
	require.Equal(t, "required", commandByPath(db, "query").Annotations[annotationResourceWorkspace])
	require.Equal(t, "optional", commandByPath(db, "query").Annotations[annotationResourceBranch])
}
