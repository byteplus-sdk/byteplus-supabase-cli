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

import "github.com/spf13/cobra"

func NewRuntimeCommandTree(root *cobra.Command, ctx RuntimeContext) RuntimeCommandTree {
	tree := RuntimeCommandTree{
		Groups: []CommandGroup{
			localDevelopmentCommandGroup(ctx),
			managementAPICommandGroup(ctx),
		},
	}
	commandsByGroup := make([][]*cobra.Command, len(tree.Groups))
	for groupIndex, group := range tree.Groups {
		for _, factory := range group.Factories {
			command := factory(ctx)
			if command == nil {
				continue
			}
			command.GroupID = group.Group.ID
			commandsByGroup[groupIndex] = append(commandsByGroup[groupIndex], command)
		}
	}
	for groupIndex, group := range tree.Groups {
		if !hasCommandGroup(root, group.Group.ID) {
			root.AddGroup(group.Group)
		}
		for _, command := range commandsByGroup[groupIndex] {
			root.AddCommand(command)
		}
	}
	for _, factory := range newUngroupedCommandFactories() {
		if command := factory(ctx); command != nil {
			root.AddCommand(command)
		}
	}
	return tree
}

type RuntimeCommandTree struct {
	Groups []CommandGroup
}

type CommandGroup struct {
	Group     *cobra.Group
	Factories []CommandFactory
}

type CommandFactory func(RuntimeContext) *cobra.Command

func runtimeCommandGroups() []*cobra.Group {
	return []*cobra.Group{
		{ID: groupLocalDev, Title: "Local Development:"},
		{ID: groupManagementAPI, Title: "Management APIs:"},
	}
}

func runtimeCommandGroup(groupID string) *cobra.Group {
	for _, group := range runtimeCommandGroups() {
		if group.ID == groupID {
			return group
		}
	}
	return nil
}

func commandByPath(root *cobra.Command, path ...string) *cobra.Command {
	command := root
	if command == nil {
		return nil
	}
	for _, name := range path {
		command = findSubcommand(command, name)
		if command == nil {
			return nil
		}
	}
	return command
}

func localDevelopmentCommandGroup(ctx RuntimeContext) CommandGroup {
	_ = ctx
	return CommandGroup{
		Group: runtimeCommandGroup(groupLocalDev),
		Factories: []CommandFactory{
			newConfigureCmd,
			newLoginCmd,
			newLogoutCmd,
			newStatusCmd,
			newInitCmd,
			newGenCmd,
			newInspectCmd,
			newMCPCommand,
		},
	}
}

func managementAPICommandGroup(ctx RuntimeContext) CommandGroup {
	_ = ctx
	return CommandGroup{
		Group: runtimeCommandGroup(groupManagementAPI),
		Factories: []CommandFactory{
			newProjectsCmd,
			newWorkspacesCmd,
			newBranchesCmd,
			newComputesCmd,
			newEndpointsCmd,
			newAIGatewayCmd,
			newAuthCmd,
			newDBCmd,
			newFunctionsCmd,
			newPagesCmd,
			newSandboxCmd,
			newTemplatesCmd,
			newSecretsCmd,
			newStorageCmd,
			newSeedCmd,
		},
	}
}

// newSkillsCmd and newUpdateCmd are mounted without a group so they render
// under Additional Commands, matching the upstream Supabase and Volcengine
// layouts.
func newUngroupedCommandFactories() []CommandFactory {
	return []CommandFactory{
		newSkillsCmd,
		newUpdateCmd,
	}
}

func newInspectCmd(RuntimeContext) *cobra.Command {
	return inspectCmd
}

func hasCommandGroup(root *cobra.Command, groupID string) bool {
	for _, group := range root.Groups() {
		if group.ID == groupID {
			return true
		}
	}
	return false
}
