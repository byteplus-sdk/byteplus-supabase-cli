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

func TestWorkspaceCommandFactoryBuildsIndependentTrees(t *testing.T) {
	firstProjects := newProjectsCmd(ResolveRuntimeContext())
	firstWorkspaces := newWorkspacesCmd(ResolveRuntimeContext())
	secondProjects := newProjectsCmd(ResolveRuntimeContext())
	secondWorkspaces := newWorkspacesCmd(ResolveRuntimeContext())

	require.Equal(t, "workspaces", firstWorkspaces.Name())
	require.Equal(t, "projects", firstProjects.Name())
	require.NotSame(t, firstWorkspaces, secondWorkspaces)
	require.NotSame(t, firstProjects, secondProjects)
	require.NotSame(t, firstWorkspaces.Commands()[0], secondWorkspaces.Commands()[0])
	require.NotSame(t, firstProjects.Commands()[0], secondProjects.Commands()[0])
}

func TestWorkspaceCommandFactoriesBuildIndependentParents(t *testing.T) {
	firstProjects := newProjectsCmd(ResolveRuntimeContext())
	firstWorkspaces := newWorkspacesCmd(ResolveRuntimeContext())
	secondProjects := newProjectsCmd(ResolveRuntimeContext())
	secondWorkspaces := newWorkspacesCmd(ResolveRuntimeContext())

	require.Equal(t, "projects", firstProjects.Name())
	require.Equal(t, "workspaces", firstWorkspaces.Name())
	require.NotSame(t, firstProjects, secondProjects)
	require.NotSame(t, firstWorkspaces, secondWorkspaces)
}

func TestWorkspaceCommandSpecsAreDeclared(t *testing.T) {
	workspaces := newWorkspacesCmd(ResolveRuntimeContext())
	projects := newProjectsCmd(ResolveRuntimeContext())

	require.Equal(t, MutationReadOnly, commandByPath(projects, "list").Annotations[annotationMutation])
	require.Equal(t, MutationDestructive, commandByPath(workspaces, "delete").Annotations[annotationMutation])
	require.Equal(t, "true", commandByPath(workspaces, "network-acl", "delete").Annotations[annotationRequiresConfirmation])
	require.Equal(t, MutationReadOnly, commandByPath(workspaces, "workspace-settings", "get").Annotations[annotationMutation])
	require.Equal(t, "required", commandByPath(workspaces, "list").Annotations[annotationResourceProject])
}

func TestWorkspaceCommandFactoryIncludesExpectedSubcommands(t *testing.T) {
	workspace := newWorkspacesCmd(ResolveRuntimeContext())
	projects := newProjectsCmd(ResolveRuntimeContext())
	require.NotEmpty(t, workspace.Commands())
	require.NotEmpty(t, projects.Commands())

	workspaceNames := make(map[string]bool)
	for _, command := range workspace.Commands() {
		workspaceNames[command.Name()] = true
	}
	require.True(t, workspaceNames["list"])
	require.True(t, workspaceNames["create"])

	projectNames := make(map[string]bool)
	for _, command := range projects.Commands() {
		projectNames[command.Name()] = true
	}
	require.True(t, projectNames["list"])
	require.True(t, projectNames["search"])
}
