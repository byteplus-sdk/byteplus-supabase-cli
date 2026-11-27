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

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestApplyCommandSpecDeclaresCapabilityAndResourceFlags(t *testing.T) {
	command := &cobra.Command{Use: "list"}
	ApplyCommandSpec(command, CommandSpec{
		Plane:    PlaneControl,
		Mutation: MutationReadOnly,
		Resources: resources.ResourceRequirement{
			Project:   resources.Optional,
			Workspace: resources.Required,
			Branch:    resources.Optional,
		},
	})

	require.Equal(t, PlaneControl, command.Annotations[annotationPlane])
	require.Equal(t, MutationReadOnly, command.Annotations[annotationMutation])
	require.Equal(t, "false", command.Annotations[annotationRequiresConfirmation])
	require.Equal(t, "optional", command.Annotations[annotationResourceProject])
	require.Equal(t, "required", command.Annotations[annotationResourceWorkspace])
	require.Equal(t, "optional", command.Annotations[annotationResourceBranch])
	require.Equal(t, "none", command.Annotations[annotationResourceCompute])
	require.NotNil(t, command.Flags().Lookup("workspace-id"))
	require.NotNil(t, command.Flags().Lookup("branch-id"))
	require.Nil(t, command.Flags().Lookup("project-id"))
	require.Nil(t, command.Flags().Lookup("compute-id"))
}

func TestAddSpecCommandsAppliesMetadataToChildren(t *testing.T) {
	parent := &cobra.Command{Use: "branches"}
	child := &cobra.Command{Use: "delete"}
	addSpecCommands(parent, []specCommand{{
		Command: child,
		Spec: CommandSpec{
			Plane:                PlaneControl,
			Mutation:             MutationDestructive,
			RequiresConfirmation: true,
		},
	}})

	require.Same(t, child, commandByPath(parent, "delete"))
	require.Equal(t, MutationDestructive, child.Annotations[annotationMutation])
	require.Equal(t, "true", child.Annotations[annotationRequiresConfirmation])
}
