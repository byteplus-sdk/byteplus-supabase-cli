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

// Package skills contains the standalone CLI Skill state helpers.
//
// The package owns the standalone CLI Skill lifecycle and state bookkeeping.
package skills

import (
	"context"
	"io"
	"time"
)

const (
	skillName     = "byteplus-supabase"
	bundledSource = "npm-bundled"

	// registry is pinned rather than inherited from the user's npm config so the
	// package always resolves from the public npm registry.
	registry = "https://registry.npmjs.org"

	envNoNotifier  = "BYTED_SUPABASE_CLI_NO_SKILLS_NOTIFIER"
	installTimeout = 2 * time.Minute
)

// Name returns the bundled standalone CLI Skill name.
func Name() string { return skillName }

type InstallSpec struct {
	Name string
	// Progress, when non-nil, receives the installer's output as it arrives so a
	// terminal caller can see the download happening. Output is captured into
	// CmdResult either way, for the failure detail. Machine-readable callers
	// (--json) leave it nil.
	Progress io.Writer
}

// Runner installs the skill; tests inject a fake implementation.
type Runner interface {
	Install(ctx context.Context, spec InstallSpec, force bool) *CmdResult
}

// SyncOptions controls a Sync call.
type SyncOptions struct {
	Version  string           // CLI version to stamp into state; "" is treated as dev (still installs)
	Force    bool             // reinstall even if the skill is current
	Runner   Runner           // nil → default bundled-skill runner
	Now      func() time.Time // nil → time.Now
	Progress io.Writer        // nil → installer output is captured but not echoed
}

// SyncResult is the outcome of a Sync call.
type SyncResult struct {
	Action  string // "synced" | "failed"
	Skill   string
	Version string
	Err     error
	Detail  string // trailing combined output on failure (for JSON/debug)
}

// Sync installs (or reinstalls) the skill and records the version in the global
// state file. It is retained for compatibility with legacy callers.
func Sync(ctx context.Context, opts SyncOptions) *SyncResult {
	if opts.Runner == nil {
		opts.Runner = bundledSkillRunner{}
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	name := Name()
	res := &SyncResult{Skill: name, Version: opts.Version}

	cmd := opts.Runner.Install(ctx, InstallSpec{
		Name:     name,
		Progress: opts.Progress,
	}, opts.Force)
	if cmd == nil || cmd.Err != nil {
		res.Action = "failed"
		res.Detail = combinedTail(cmd)
		if cmd != nil && cmd.Err != nil {
			res.Err = cmd.Err
		} else {
			res.Err = errEmptyResult
		}
		return res
	}

	res.Action = "synced"
	state := State{
		Skill:     name,
		Source:    bundledSource,
		Version:   opts.Version,
		UpdatedAt: opts.Now().UTC().Format(time.RFC3339),
	}
	if err := WriteState(state); err != nil {
		// The skill is installed; only the bookkeeping failed. Surface it but
		// don't call the whole sync a failure — the next run just re-checks.
		res.Err = err
		res.Detail = "skill installed but state not written: " + err.Error()
	}
	return res
}

// IsSynced reports whether the recorded skill version matches version (both
// normalized). Used by the update path to avoid re-running npx every time.
func IsSynced(version string) bool {
	state, ok, err := ReadState()
	if err != nil || !ok || state.Source != bundledSource || state.Version == "" {
		return false
	}
	return normalizeVersion(state.Version) == normalizeVersion(version)
}
