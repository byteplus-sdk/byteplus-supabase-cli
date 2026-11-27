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
	"strconv"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/cobra"
)

const (
	PlaneControl = "control"
	PlaneData    = "data"
	PlaneLocal   = "local"
)

const (
	MutationReadOnly     = "readonly"
	MutationWriteCapable = "write-capable"
	MutationReversible   = "reversible"
	MutationDestructive  = "destructive"
)

const (
	annotationPlane                = "cli.plane"
	annotationMutation             = "cli.mutation"
	annotationRequiresConfirmation = "cli.requires_confirmation"
	annotationResourceProject      = "cli.resource.project"
	annotationResourceWorkspace    = "cli.resource.workspace"
	annotationResourceBranch       = "cli.resource.branch"
	annotationResourceCompute      = "cli.resource.compute"
)

type CommandSpec struct {
	Plane                string
	Mutation             string
	Resources            resources.ResourceRequirement
	RequiresConfirmation bool
}

func ApplyCommandSpec(command *cobra.Command, spec CommandSpec) {
	if command.Annotations == nil {
		command.Annotations = map[string]string{}
	}
	command.Annotations[annotationPlane] = spec.Plane
	command.Annotations[annotationMutation] = spec.Mutation
	command.Annotations[annotationRequiresConfirmation] = strconv.FormatBool(spec.RequiresConfirmation)
	command.Annotations[annotationResourceProject] = requirementValue(spec.Resources.Project)
	command.Annotations[annotationResourceWorkspace] = requirementValue(spec.Resources.Workspace)
	command.Annotations[annotationResourceBranch] = requirementValue(spec.Resources.Branch)
	command.Annotations[annotationResourceCompute] = requirementValue(spec.Resources.Compute)

	fillResourceFlag(command, spec.Resources.Workspace, "workspace-id", "Workspace ID. Prompts for one when omitted.")
	fillResourceFlag(command, spec.Resources.Branch, "branch-id", "Branch ID. Defaults to the workspace default branch.")
	fillResourceFlag(command, spec.Resources.Compute, "compute-id", "Compute ID.")
}

func fillResourceFlag(command *cobra.Command, requirement resources.Requirement, name, usage string) {
	if requirement != resources.Required && requirement != resources.Optional {
		return
	}
	// PersistentFlags are not visible through Flags(), so a parent that already
	// declared --workspace-id persistently would otherwise get a second, unbound
	// local flag whose value shadows the bound one.
	if command.Flags().Lookup(name) != nil || command.PersistentFlags().Lookup(name) != nil {
		return
	}
	command.Flags().StringVar(resourceFlagTarget(name), name, "", usage)
}

// resourceFlagTarget is the global the flag writes to. Resolvers read the flag
// first and fall back to this global, so binding it keeps both paths in sync.
func resourceFlagTarget(name string) *string {
	switch name {
	case "workspace-id":
		return &flags.Target.WorkspaceID
	case "branch-id":
		return &flags.Target.BranchID
	default:
		return &flags.Target.ComputeID
	}
}

type specCommand struct {
	Command *cobra.Command
	Spec    CommandSpec
}

func (spec CommandSpec) withMutation(mutation string) CommandSpec {
	spec.Mutation = mutation
	return spec
}

func (spec CommandSpec) withConfirmation() CommandSpec {
	spec.RequiresConfirmation = true
	return spec
}

func addSpecCommands(parent *cobra.Command, children []specCommand) {
	commands := make([]*cobra.Command, 0, len(children))
	for _, child := range children {
		ApplyCommandSpec(child.Command, child.Spec)
		commands = append(commands, child.Command)
	}
	parent.AddCommand(commands...)
}

func requirementValue(requirement resources.Requirement) string {
	if requirement == resources.Required || requirement == resources.Optional {
		return string(requirement)
	}
	return string(resources.None)
}
