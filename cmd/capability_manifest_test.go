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
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

type capabilityManifest struct {
	Version  int                    `json:"version"`
	Engines  []string               `json:"engines"`
	Commands []capabilityDefinition `json:"commands"`
}

type capabilityDefinition struct {
	Path                 string            `json:"path"`
	Engines              []string          `json:"engines"`
	Plane                string            `json:"plane"`
	Mutation             string            `json:"mutation"`
	Resources            map[string]string `json:"resources"`
	RequiresConfirmation bool              `json:"requires_confirmation"`
	Virtual              bool              `json:"virtual"`
}

func loadCapabilityManifest(t *testing.T) capabilityManifest {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	require.True(t, ok)
	body, err := os.ReadFile(filepath.Join(filepath.Dir(source), "..", "capability-manifest.json"))
	require.NoError(t, err)
	var manifest capabilityManifest
	require.NoError(t, json.Unmarshal(body, &manifest))
	return manifest
}

func commandFromManifestPath(root *cobra.Command, path string) *cobra.Command {
	var command = root
	for _, part := range strings.Split(path, " ") {
		command = commandByPath(command, part)
		if command == nil {
			return nil
		}
	}
	return command
}

func runtimeCommandTree(t *testing.T) *cobra.Command {
	t.Helper()
	root := &cobra.Command{Use: "test"}
	NewRuntimeCommandTree(root, ResolveRuntimeContext())
	return root
}

func TestCapabilityManifestMatchesStandaloneCommandTree(t *testing.T) {
	manifest := loadCapabilityManifest(t)
	require.Equal(t, 1, manifest.Version)
	require.NotEmpty(t, manifest.Commands)
	require.ElementsMatch(t, []string{"Supabase"}, manifest.Engines)

	standalone := runtimeCommandTree(t)
	seen := make(map[string]bool)
	for _, definition := range manifest.Commands {
		require.NotEmpty(t, definition.Path)
		require.NotEmpty(t, definition.Engines, definition.Path)
		for _, engine := range definition.Engines {
			require.Contains(t, manifest.Engines, engine, definition.Path)
		}
		require.Contains(t, []string{"control", "data", "local"}, definition.Plane, definition.Path)
		require.Contains(t, []string{"readonly", "write-capable", "reversible", "destructive"}, definition.Mutation, definition.Path)
		for _, resource := range []string{"project", "workspace", "branch", "compute"} {
			require.Contains(t, []string{"required", "optional", "none"}, definition.Resources[resource], definition.Path)
		}
		if definition.RequiresConfirmation {
			require.NotEqual(t, "readonly", definition.Mutation, definition.Path)
		}
		if !definition.Virtual {
			require.NotNil(t, commandFromManifestPath(standalone, definition.Path), definition.Path)
		}
		seen[definition.Path] = true
	}
	require.Len(t, seen, len(manifest.Commands))
	actual := commandPaths(standalone)
	for path := range actual {
		require.Contains(t, seen, path, "runtime command missing from capability manifest")
	}
}

// TestManifestResourceRequirementsMatchFlags keeps a declared resource level
// tied to the flag that actually supplies it, so the manifest cannot claim a
// workspace requirement for a command that never accepts --workspace-id.
func TestManifestResourceRequirementsMatchFlags(t *testing.T) {
	manifest := loadCapabilityManifest(t)
	standalone := runtimeCommandTree(t)
	// The test root is a bare cobra.Command, so register the real CLI's
	// --project-id persistent flag on it before checking inherited flags.
	standalone.PersistentFlags().String("project-id", "", "ByteAIDAP Project ID")

	// computes get names its compute positionally ("get [compute-id]"); every
	// other resource level is supplied through a flag.
	positionalTargets := map[string]string{
		"computes get": "compute",
	}
	flagForLevel := map[string]string{
		"project":   "project-id",
		"workspace": "workspace-id",
		"branch":    "branch-id",
		"compute":   "compute-id",
	}

	for _, definition := range manifest.Commands {
		if definition.Virtual {
			continue
		}
		command := commandFromManifestPath(standalone, definition.Path)
		require.NotNil(t, command, definition.Path)
		if command.HasSubCommands() {
			// Parent groups declare the resource levels of their children; the
			// flags themselves live on the leaf commands.
			continue
		}
		for level, flag := range flagForLevel {
			if definition.Resources[level] == "none" || positionalTargets[definition.Path] == level {
				continue
			}
			// --project-id is a root persistent flag, so it shows up as inherited
			// rather than local on the leaf command.
			if command.Flags().Lookup(flag) == nil && command.InheritedFlags().Lookup(flag) == nil {
				t.Fatalf("%s declares %s=%s but exposes no --%s",
					definition.Path, level, definition.Resources[level], flag)
			}
		}
	}
}

func commandPaths(root *cobra.Command) map[string]bool {
	paths := make(map[string]bool)
	var walk func(*cobra.Command)
	walk = func(command *cobra.Command) {
		if command != root && command.Name() != "help" {
			paths[commandPathFromCommand(command)] = true
		}
		for _, child := range command.Commands() {
			if child.Name() != "help" && child.Name() != "completion" && !child.Hidden {
				walk(child)
			}
		}
	}
	walk(root)
	return paths
}

func commandPathFromCommand(command *cobra.Command) string {
	var parts []string
	for current := command; current != nil && current.Parent() != nil; current = current.Parent() {
		parts = append(parts, current.Name())
	}
	for left, right := 0, len(parts)-1; left < right; left, right = left+1, right-1 {
		parts[left], parts[right] = parts[right], parts[left]
	}
	return strings.Join(parts, " ")
}
