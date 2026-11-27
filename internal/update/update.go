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

package update

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/release"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/skills"
	"github.com/go-errors/errors"
	"golang.org/x/mod/semver"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
)

const (
	// npmPackage and npmRegistry are single-sourced from internal/utils so the
	// update check (utils.GetLatestRelease) and the install here can never drift
	// to a different package name or registry.
	npmPackage        = release.DefaultPackage
	npmRegistry       = release.DefaultRegistry
	repoURL           = "https://github.com/byteplus-sdk/byteplus-supabase-cli"
	npmInstallTimeout = 10 * time.Minute
	// verifyTimeout is generous because the first run of a freshly installed
	// launcher can fetch the platform binary into the per-user cache, and
	// `--version` itself queries the registry for the latest release.
	verifyTimeout = 5 * time.Minute
	maxNpmOutput  = 2000
	osWindows     = "windows"
	binName       = "byteplus-supabase-cli"
)

var legacySkillNames = []string{
	"byteplus-supabase-cli",
	"byteplus-supabase",
	"bytedcloud-supabase-cli",
	"bytedcloud-supabase",
}

var removeLegacySkills = func(ctx context.Context, errOut io.Writer) {
	for _, skillName := range legacySkillNames {
		args := []string{"-y", "skills", "remove", skillName, "-g", "-y"}
		if err := runCommand(ctx, errOut, errOut, "npx", args...); err != nil {
			fmt.Fprintf(errOut, "Warning: legacy Skill %s cleanup skipped: %v\n", skillName, err)
		}
	}
}

func runCommand(ctx context.Context, stdout, stderr io.Writer, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

// Params controls the update command behaviour.
type Params struct {
	CheckOnly bool
	Force     bool
	JSON      bool
}

// streams bundles the machine-readable (Out, stdout) and human-readable
// (Err, stderr) output sinks. JSON envelopes go to Out; progress to Err.
type streams struct {
	Out io.Writer
	Err io.Writer
}

// --- install detection ---

type installMethod int

const (
	installNpm installMethod = iota
	installManual
)

type detectResult struct {
	method       installMethod
	resolvedPath string
	npmAvailable bool
	// npmPrefix is the global prefix that owns the installation PATH resolves
	// to. Empty means "could not tell", in which case npm's own default prefix
	// is used.
	npmPrefix string
}

func (d detectResult) canAutoUpdate() bool {
	return d.method == installNpm && d.npmAvailable
}

func (d detectResult) manualReason() string {
	if d.method == installNpm && !d.npmAvailable {
		return "installed via npm, but npm is not available in PATH"
	}
	return "not installed via npm"
}

// --- updater ---

type npmResult struct {
	stdout bytes.Buffer
	stderr bytes.Buffer
	err    error
}

func (r *npmResult) combined() string { return r.stdout.String() + r.stderr.String() }

// Updater manages self-update operations. Platform-specific methods
// (PrepareSelfReplace, CleanupStaleFiles, CanRestorePreviousVersion) live in
// selfreplace_unix.go and selfreplace_windows.go.
type Updater struct {
	backupCreated bool
}

func newUpdater() *Updater { return &Updater{} }

func (u *Updater) resolveExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

// detectInstallMethod determines how the CLI was installed (npm vs manual),
// whether npm is available for an automatic update, and which npm prefix the
// update has to land in.
func (u *Updater) detectInstallMethod() detectResult {
	exe, err := u.resolveExe()
	if err != nil {
		return detectResult{method: installManual}
	}
	method := installManual
	if strings.Contains(exe, "node_modules") {
		method = installNpm
	}
	npmAvailable, prefix := false, ""
	if method == installNpm {
		if _, err := exec.LookPath("npm"); err == nil {
			npmAvailable = true
		}
		prefix = installedPrefix(exe)
	}
	return detectResult{method: method, resolvedPath: exe, npmAvailable: npmAvailable, npmPrefix: prefix}
}

// installedPrefix reports the npm prefix the update has to write to: the one
// recorded when the CLI was installed (see InstallState), else the one holding
// the CLI that PATH resolves to, else the one holding the running binary.
//
// The recorded location is authoritative because the installer knows it exactly;
// the fallbacks only matter for installs made before it was recorded, or by a
// plain `npm install -g`, and heal themselves on the first successful update.
func installedPrefix(exe string) string {
	if prefix := recordedPrefix(); prefix != "" {
		return prefix
	}
	if launcher, err := launcherOnPath(); err == nil {
		if prefix := npmPrefixFor(launcher); prefix != "" {
			return prefix
		}
	}
	return npmPrefixFor(exe)
}

// launcherOnPath returns the path PATH resolves the CLI to, with symlinks
// followed. This is the launcher the *next* invocation runs, so it is both what
// an update must replace and what verifyBinary ends up checking.
func launcherOnPath() (string, error) {
	p, err := exec.LookPath(binName)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return resolved, nil
	}
	return p, nil
}

// npmPrefixFor derives the npm global prefix containing p, which npm lays out as
// <prefix>/lib/node_modules/<pkg>/... on Unix and <prefix>\node_modules\<pkg>\...
// on Windows. Returns "" when p is not inside an npm prefix.
func npmPrefixFor(p string) string {
	sep := string(filepath.Separator)
	if i := strings.Index(p, sep+"node_modules"+sep); i > 0 {
		prefix := p[:i]
		if !isWindows() && filepath.Base(prefix) == "lib" {
			prefix = filepath.Dir(prefix)
		}
		// The launcher keeps a versioned binary cache under the CLI runtime
		// cache, laid out like an npm prefix.
		// That tree is disposable and version-scoped, not an install target.
		if base := filepath.Base(prefix); semver.IsValid("v" + strings.TrimPrefix(base, "v")) {
			return ""
		}
		return prefix
	}
	// Windows bin shims (.cmd/.ps1) sit directly in the prefix and are not
	// symlinks, so confirm the package tree is really beside them before
	// treating that directory as a prefix.
	if isWindows() {
		dir := filepath.Dir(p)
		if _, err := os.Stat(filepath.Join(dir, "node_modules", filepath.FromSlash(npmPackage), "package.json")); err == nil {
			return dir
		}
	}
	return ""
}

// runNpmInstall executes `npm install -g <npmPackage>@<version> --registry
// <npmRegistry>`, pinned to prefix when one was detected.
func (u *Updater) runNpmInstall(ctx context.Context, version, prefix string) *npmResult {
	r := &npmResult{}
	npmPath, err := exec.LookPath("npm")
	if err != nil {
		r.err = errors.Errorf("npm not found in PATH: %w", err)
		return r
	}
	ctx, cancel := context.WithTimeout(ctx, npmInstallTimeout)
	defer cancel()
	args := []string{"install", "-g", npmPackage + "@" + version, "--registry", npmRegistry}
	if prefix != "" {
		args = append(args, "--prefix", prefix)
	}
	cmd := exec.CommandContext(ctx, npmPath, args...)
	// Keep npm's configuration context independent from the caller's project.
	// A project .npmrc may set prefix=... or make npm reject an explicit prefix.
	cmd.Dir = os.TempDir()
	cmd.Stdout = &r.stdout
	cmd.Stderr = &r.stderr
	r.err = cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		r.err = errors.Errorf("npm install timed out after %s", npmInstallTimeout)
	}
	return r
}

// verifyBinary runs `byteplus-supabase-cli --version` and checks the reported
// version matches expected (both stripped of any leading "v"). PATH resolution
// is preferred so npm's freshly-linked global bin is picked up.
func (u *Updater) verifyBinary(ctx context.Context, expected string) error {
	exe, err := exec.LookPath(binName)
	if err != nil {
		if exe, err = u.resolveExe(); err != nil {
			return errors.Errorf("cannot locate binary: %w", err)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, exe, "--version").Output()
	if ctx.Err() == context.DeadlineExceeded {
		return errors.New("binary verification timed out")
	}
	if err != nil {
		return errors.Errorf("binary not executable: %w", err)
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) == 0 {
		return errors.New("empty version output")
	}
	actual := strings.TrimPrefix(fields[len(fields)-1], "v")
	want := strings.TrimPrefix(expected, "v")
	if actual != want {
		return errors.Errorf("expected version %s, got %q from %s", expected, actual, exe)
	}
	return nil
}

// --- orchestration ---

// Run is the entry point for the `update` command. The actual update is always
// delegated to npm (never a silent binary swap) so npm keeps owning the version
// bookkeeping; on Windows the running .exe is renamed to .old first and rolled
// back if the install or verification fails.
func Run(ctx context.Context, params Params, stdout, stderr io.Writer) error {
	s := streams{Out: stdout, Err: stderr}
	updater := newUpdater()
	if !params.CheckOnly {
		updater.CleanupStaleFiles()
	}

	latest, err := release.DefaultClient().GetLatestVersion(ctx)
	if err != nil {
		return emitError(s, params, "network", fmt.Sprintf("failed to check latest version: %s", err), nil)
	}
	if !semver.IsValid(latest) {
		return emitError(s, params, "update_error", fmt.Sprintf("invalid version from registry: %q", latest), nil)
	}

	cur := strings.TrimSpace(utils.Version)
	if !params.Force && isUpToDate(latest, cur) {
		return reportAlreadyUpToDate(ctx, s, params, cur, latest)
	}

	detect := updater.detectInstallMethod()

	if params.CheckOnly {
		return reportCheckResult(s, params, cur, latest, detect)
	}

	if !detect.canAutoUpdate() {
		return doManualUpdate(ctx, s, params, cur, latest, detect)
	}
	return doNpmUpdate(ctx, s, params, updater, cur, latest, detect)
}

func isUpToDate(latest, cur string) bool {
	return !IsNewer(latest, cur)
}

// IsNewer reports whether latest (a "v"-prefixed semver from the registry) is
// strictly newer than the running version current (with or without the "v").
// The comparison uses release cores: a dev build stamped from git describe
// (0.1.20-8-gc45ca44) is semver-prerelease and would otherwise rank below its
// own base release, re-suggesting an "upgrade" to code it is already ahead of.
// An empty or unparseable current version counts as outdated.
func IsNewer(latest, current string) bool {
	cv := "v" + strings.TrimPrefix(strings.TrimSpace(current), "v")
	if !semver.IsValid(cv) {
		return semver.IsValid(latest)
	}
	cv = strings.TrimSuffix(cv, semver.Prerelease(cv))
	return semver.Compare(latest, cv) > 0
}

func doNpmUpdate(ctx context.Context, s streams, params Params, updater *Updater, cur, latest string, detect detectResult) error {
	restore, err := updater.PrepareSelfReplace()
	if err != nil {
		return emitError(s, params, "update_error", fmt.Sprintf("failed to prepare update: %s", err), nil)
	}

	// The prefix is deliberately not printed: it is bookkeeping, not something
	// the user has to know or act on. It surfaces only in --json, in --debug, and
	// in the reinstall hint after a failure, where it is actionable.
	if !params.JSON {
		fmt.Fprintf(s.Err, "Updating byteplus-supabase-cli %s %s %s via npm ...\n", displayVersion(cur), symArrow(), latest)
	}
	fmt.Fprintf(utils.GetDebugLogger(), "installing into npm prefix: %s\n", displayPrefix(detect.npmPrefix))

	res := updater.runNpmInstall(ctx, strings.TrimPrefix(latest, "v"), detect.npmPrefix)
	if res.err != nil {
		restore()
		combined := res.combined()
		hint := permissionHint(combined)
		if !params.JSON && combined != "" {
			fmt.Fprint(s.Err, combined)
		}
		msg := fmt.Sprintf("npm install failed: %s", res.err)
		if hint != "" {
			msg += "\n  " + hint
		}
		return emitError(s, params, "update_error", msg, map[string]any{
			"detail": truncate(combined, maxNpmOutput),
			"hint":   hint,
		})
	}

	if err := updater.verifyBinary(ctx, latest); err != nil {
		restore()
		hint := verificationFailureHint(updater, latest, detect.npmPrefix)
		msg := fmt.Sprintf("new binary verification failed: %s\n  %s", err, hint)
		return emitError(s, params, "update_error", msg, map[string]any{"hint": hint})
	}

	// Now that the install is known good, persist where it went so the next
	// upgrade needs no detection — including for installs that predate the state
	// file, which is how they heal. The bin recorded is the PATH entry, matching
	// what bin/install.js writes (not the symlink target it resolves to).
	bin, _ := exec.LookPath(binName)
	recordInstall(detect.npmPrefix, bin, strings.TrimPrefix(latest, "v"))

	// Skill cleanup is best effort. A missing legacy Skill makes `skills remove`
	// return an error, but must never turn a successful CLI update into a failure.
	removeLegacySkills(ctx, s.Err)
	skillWarning := syncBundledSkill(ctx, latest, s.Err, params.JSON)
	if params.JSON {
		env := map[string]any{
			"ok": true, "previous_version": cur, "current_version": latest,
			"latest_version": latest, "action": "updated",
			"message": fmt.Sprintf("byteplus-supabase-cli updated to %s", latest),
			"prefix":  detect.npmPrefix,
			"url":     releasesURL(),
		}
		if skillWarning != "" {
			env["skill_warning"] = skillWarning
		}
		return emitJSON(s.Out, env)
	}
	if skillWarning != "" {
		fmt.Fprintf(s.Err, "⚠ CLI updated, but %s Skill sync failed: %s\n", skills.Name(), skillWarning)
	}
	fmt.Fprintf(s.Err, "\n%s Successfully updated byteplus-supabase-cli %s %s %s\n", symOK(), displayVersion(cur), symArrow(), latest)
	return nil
}

func syncBundledSkill(ctx context.Context, version string, progress io.Writer, asJSON bool) string {
	var output io.Writer
	if !asJSON {
		output = progress
	}
	result := skills.Sync(ctx, skills.SyncOptions{
		Version:  strings.TrimPrefix(version, "v"),
		Force:    true,
		Progress: output,
	})
	if result.Err != nil {
		if result.Detail != "" {
			return result.Err.Error() + ": " + result.Detail
		}
		return result.Err.Error()
	}
	return ""
}

// manualInstallCommand returns the copy-pasteable npm command that installs the
// given version from the public npm registry, matching what runNpmInstall does —
// including the prefix, without which the command would install into npm's
// default global prefix instead of the one actually on PATH.
func manualInstallCommand(latest, prefix string) string {
	cmd := fmt.Sprintf("npm install -g %s@%s --registry %s", npmPackage, strings.TrimPrefix(latest, "v"), npmRegistry)
	if prefix != "" {
		cmd += " --prefix " + prefix
	}
	return cmd
}

func doManualUpdate(ctx context.Context, s streams, params Params, cur, latest string, detect detectResult) error {
	reason := detect.manualReason()
	if params.JSON {
		env := map[string]any{
			"ok": true, "previous_version": cur, "latest_version": latest,
			"action":  "manual_required",
			"message": fmt.Sprintf("automatic update unavailable: %s (path: %s)", reason, detect.resolvedPath),
			"command": manualInstallCommand(latest, detect.npmPrefix),
			"url":     releasesURL(),
		}
		return emitJSON(s.Out, env)
	}
	fmt.Fprintf(s.Err, "Automatic update unavailable: %s (path: %s).\n\n", reason, detect.resolvedPath)
	fmt.Fprintf(s.Err, "Update manually:\n  %s\n", manualInstallCommand(latest, detect.npmPrefix))
	return nil
}

func reportCheckResult(s streams, params Params, cur, latest string, detect detectResult) error {
	canAutoUpdate := detect.canAutoUpdate()
	if params.JSON {
		return emitJSON(s.Out, map[string]any{
			"ok": true, "current_version": cur, "latest_version": latest,
			"action": "update_available", "auto_update": canAutoUpdate,
			"message": fmt.Sprintf("update available: %s %s %s", displayVersion(cur), symArrow(), latest),
			"url":     releasesURL(),
		})
	}
	fmt.Fprintf(s.Err, "Update available: %s %s %s\n", displayVersion(cur), symArrow(), latest)
	fmt.Fprintf(s.Err, "  Releases: %s\n", releasesURL())
	if canAutoUpdate {
		fmt.Fprintf(s.Err, "\nRun `byteplus-supabase-cli update` to install.\n")
	} else {
		fmt.Fprintf(s.Err, "\nNot installed via npm; update manually:\n  %s\n", manualInstallCommand(latest, detect.npmPrefix))
	}
	return nil
}

func reportAlreadyUpToDate(_ context.Context, s streams, params Params, cur, latest string) error {
	if params.JSON {
		env := map[string]any{
			"ok": true, "current_version": cur, "latest_version": latest,
			"action":  "already_up_to_date",
			"message": fmt.Sprintf("byteplus-supabase-cli %s is already up to date", displayVersion(cur)),
		}
		return emitJSON(s.Out, env)
	}
	fmt.Fprintf(s.Err, "%s byteplus-supabase-cli %s is already up to date\n", symOK(), displayVersion(cur))
	return nil
}

// --- output helpers ---

// emitError prints a JSON error envelope (when --json) and returns an error so
// the root command exits non-zero; non-JSON callers rely on the returned error
// being printed by the root error handler.
func emitError(s streams, params Params, errType, msg string, extra map[string]any) error {
	if params.JSON {
		e := map[string]any{"type": errType, "message": msg}
		for k, v := range extra {
			if str, ok := v.(string); ok && str == "" {
				continue
			}
			e[k] = v
		}
		_ = emitJSON(s.Out, map[string]any{"ok": false, "error": e})
	}
	return errors.New(msg)
}

func emitJSON(w io.Writer, payload map[string]any) error {
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return errors.Errorf("failed to encode json: %w", err)
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

func permissionHint(npmOutput string) string {
	if runtime.GOOS != osWindows && strings.Contains(npmOutput, "EACCES") {
		return "Permission denied. Try `sudo byteplus-supabase-cli update`, or fix your npm global prefix: https://docs.npmjs.com/resolving-eacces-permissions-errors"
	}
	return ""
}

func verificationFailureHint(u *Updater, latest, prefix string) string {
	if u.CanRestorePreviousVersion() {
		return "the previous version has been restored"
	}
	return "automatic rollback is unavailable; reinstall manually: " + reinstallCommand(latest, prefix)
}

// reinstallCommand returns the command to repair an npm global install by hand.
func reinstallCommand(latest, prefix string) string {
	return manualInstallCommand(latest, prefix)
}

// displayPrefix labels an empty prefix in debug output, where "" would read as a
// missing value rather than "npm decides".
func displayPrefix(p string) string {
	if p == "" {
		return "(npm default)"
	}
	return p
}

func displayVersion(v string) string {
	if v == "" {
		return "(dev)"
	}
	return "v" + strings.TrimPrefix(v, "v")
}

func releasesURL() string { return repoURL + "/releases" }

func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[len(r)-maxLen:])
}

// --- terminal symbols (ASCII fallback on Windows) ---

func isWindows() bool { return runtime.GOOS == osWindows }

func symOK() string {
	if isWindows() {
		return "[OK]"
	}
	return "✓"
}

func symArrow() string {
	if isWindows() {
		return "->"
	}
	return "→"
}
