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
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/go-errors/errors"
	"github.com/spf13/cobra"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/skills"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
)

func newSkillsCmd(runtime RuntimeContext) *cobra.Command {
	var skillsForce, skillsJSON bool
	skillsCmd := &cobra.Command{
		Use:   "skills",
		Short: skillsShort(),
		Long:  skillsLong(),
	}
	skillsInstallCmd := &cobra.Command{
		Use:     "install",
		Short:   skillsInstallShort(),
		Long:    skillsInstallLong(),
		Example: skillsInstallExample(),
		Aliases: []string{"update", "sync"},
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSkillsInstall(cmd.Context(), skillsForce, skillsJSON || utils.OutputFormat.Value == utils.OutputJson, os.Stdout, os.Stderr)
		},
	}
	skillsStatusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show the installed skill version and sync state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSkillsStatus(skillsJSON || utils.OutputFormat.Value == utils.OutputJson, os.Stdout, os.Stderr)
		},
	}
	skillsInstallCmd.Flags().BoolVar(&skillsForce, "force", false, "Reinstall even if already in sync.")
	skillsInstallCmd.Flags().BoolVar(&skillsJSON, "json", false, "Output structured JSON.")
	skillsStatusCmd.Flags().BoolVar(&skillsJSON, "json", false, "Output structured JSON.")
	skillsCmd.AddCommand(skillsInstallCmd, skillsStatusCmd)
	return skillsCmd
}

func runSkillsInstall(ctx context.Context, force, asJSON bool, stdout, stderr io.Writer) error {
	version := strings.TrimSpace(utils.Version)

	if !force && skills.IsSynced(version) {
		if asJSON {
			return writeJSON(stdout, map[string]any{
				"ok": true, "action": "in_sync", "skill": skills.Name(), "version": version,
				"message": fmt.Sprintf("%s skill is already in sync", skills.Name()),
			})
		}
		fmt.Fprintf(stderr, "✓ %s skill is already in sync (use --force to reinstall)\n", skills.Name())
		return nil
	}

	// Echo the installer's output in text mode: npm can legitimately run for a
	// minute, which reads as a freeze if nothing is printed. --json stays silent
	// so its stdout remains one parseable envelope.
	var progress io.Writer
	if !asJSON {
		fmt.Fprintf(stderr, "Installing %s skill from the npm package ...\n", skills.Name())
		progress = stderr
	}
	res := skills.Sync(ctx, skills.SyncOptions{Version: version, Force: force, Progress: progress})

	if res.Action == "failed" {
		msg := fmt.Sprintf("skill install failed: %s", res.Err)
		if asJSON {
			_ = writeJSON(stdout, map[string]any{
				"ok": false, "skill": skills.Name(),
				"error": map[string]any{"message": msg, "detail": res.Detail},
			})
		} else if res.Detail != "" {
			fmt.Fprintln(stderr, res.Detail)
		}
		return errors.New(msg)
	}

	if asJSON {
		env := map[string]any{
			"ok": true, "action": "synced", "skill": res.Skill, "version": res.Version,
			"message": fmt.Sprintf("%s skill installed", res.Skill),
		}
		if res.Err != nil {
			env["warning"] = res.Err.Error()
		}
		return writeJSON(stdout, env)
	}
	if res.Err != nil {
		fmt.Fprintf(stderr, "⚠ %s skill installed (state not saved: %v)\n", res.Skill, res.Err)
		return nil
	}
	fmt.Fprintf(stderr, "✓ %s skill installed\n", res.Skill)
	return nil
}

func runSkillsStatus(asJSON bool, stdout, stderr io.Writer) error {
	version := strings.TrimSpace(utils.Version)
	state, ok, err := skills.ReadState()
	if err != nil {
		return errors.Errorf("failed to read skills state: %w", err)
	}

	// "installed" is keyed off the presence of a state record (written only on a
	// successful install), NOT off a non-empty version: a dev build stamps an
	// empty version but the skill is still installed. The version only drives
	// drift detection, which is disabled when either side is unversioned.
	installed := ok && state.Skill != ""
	versionTracked := installed && state.Version != "" && version != ""
	inSync := versionTracked && skills.IsSynced(version)

	if asJSON {
		env := map[string]any{
			"ok": true, "skill": skills.Name(), "cli_version": version,
			"installed": installed, "in_sync": inSync, "version_tracked": versionTracked,
		}
		if installed {
			env["skill_version"] = state.Version
			env["source"] = state.Source
			env["updated_at"] = state.UpdatedAt
		}
		return writeJSON(stdout, env)
	}

	if !installed {
		fmt.Fprintf(stderr, "%s skill: not installed\n", skills.Name())
		fmt.Fprintln(stderr, "Install it with: "+skills.InstallCommand())
		return nil
	}
	if !versionTracked {
		// Dev build (CLI or skill version unknown): installed, but we can't
		// compare versions, so don't claim in-sync / out-of-date.
		fmt.Fprintf(stderr, "%s skill: installed (version not tracked on this build)\n", skills.Name())
		return nil
	}
	status := "in sync"
	if !inSync {
		status = "out of date"
	}
	fmt.Fprintf(stderr, "%s skill: installed (synced for v%s, CLI v%s) — %s\n",
		skills.Name(), strings.TrimPrefix(state.Version, "v"), strings.TrimPrefix(version, "v"), status)
	if !inSync {
		fmt.Fprintln(stderr, "Update it with: "+skills.InstallCommand())
	}
	return nil
}

func writeJSON(w io.Writer, payload map[string]any) error {
	return utils.EncodeOutput(utils.OutputJson, w, payload)
}

func skillsStructuredOutput() bool {
	return utils.OutputFormat.Value == utils.OutputJson
}

func skillsShort() string {
	return fmt.Sprintf("Manage the standalone %s skill", skills.Name())
}

func skillsLong() string {
	return fmt.Sprintf(`Install and inspect the standalone %s skill.

The skill is copied from the npm package bundled with this CLI.
It is refreshed by the npm installer.`,
		skills.Name())
}

func skillsInstallShort() string {
	return fmt.Sprintf("Install or update the standalone %s skill", skills.Name())
}

func skillsInstallLong() string {
	return fmt.Sprintf(`Install or update the standalone %s skill, pinning it to this CLI version.

Runs: npx --yes --registry=https://registry.npmjs.org \
        @byteplus-supabase/cli@latest install --force

The skill is copied from the npm package bundled with this CLI.
Use --json for structured output (for scripts and AI agents).`,
		skills.Name())
}

func skillsInstallExample() string {
	cli := skills.CLIName()
	return fmt.Sprintf(`  %s skills install
  %s skills install --force
  %s skills install --json`, cli, cli, cli)
}
