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
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		name    string
		latest  string
		current string
		want    bool
	}{
		{"newer release available", "v0.1.21", "0.1.20", true},
		{"same release", "v0.1.20", "0.1.20", false},
		{"older release on registry", "v0.1.19", "0.1.20", false},
		// A git-describe dev build is ahead of its base tag; the registry
		// release with the same core must not count as newer.
		{"dev build ahead of its tag", "v0.1.20", "0.1.20-8-gc45ca44", false},
		{"dev build behind a newer release", "v0.1.21", "0.1.20-8-gc45ca44", true},
		{"v-prefixed current", "v0.1.21", "v0.1.20", true},
		{"empty current counts as outdated", "v0.1.20", "", true},
		{"garbage current counts as outdated", "v0.1.20", "not-a-version", true},
		{"invalid latest never nags", "", "0.1.20", false},
		{"both invalid", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsNewer(tt.latest, tt.current))
		})
	}
}

func TestNpmPrefixFor(t *testing.T) {
	if runtime.GOOS == osWindows {
		t.Skip("unix npm layout")
	}
	tests := []struct {
		name string
		path string
		want string
	}{
		// The prefix the bundled installer creates and prepends to PATH; a plain
		// `npm install -g` misses it, which is the bug this detection fixes.
		{
			name: "per-user prefix from bin/install.js",
			path: "/home/u/npm/lib/node_modules/@byteplus-supabase/cli/bin/cli.js",
			want: "/home/u/npm",
		},
		{
			name: "npm default global prefix",
			path: "/usr/local/lib/node_modules/@byteplus-supabase/cli/bin/cli.js",
			want: "/usr/local",
		},
		{
			name: "platform binary inside a prefix",
			path: "/home/u/.local/lib/node_modules/@byteplus-supabase/cli-darwin-arm64/bin/byteplus-supabase-cli",
			want: "/home/u/.local",
		},
		// The launcher's per-user cache mimics an npm prefix but is disposable and
		// version-scoped, so it must never be used as an install target.
		{
			name: "versioned launcher cache is not a prefix",
			path: "/home/u/.byteplus-supabase/cache/native/0.2.2/lib/node_modules/@byteplus-supabase/cli-darwin-arm64/bin/byteplus-supabase-cli",
			want: "",
		},
		{
			name: "manual install outside npm",
			path: "/usr/local/bin/byteplus-supabase-cli",
			want: "",
		},
		{
			name: "node_modules without a lib parent",
			path: "/opt/tools/node_modules/@byteplus-supabase/cli/bin/cli.js",
			want: "/opt/tools",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, filepath.FromSlash(tt.want), npmPrefixFor(filepath.FromSlash(tt.path)))
		})
	}
}

// The regression this guards: the binary that PATH resolves to lives in one npm
// prefix while the running process lives in another (the launcher's cache, a
// second install, npm's default prefix). The update has to target the former,
// otherwise it installs a copy nobody runs and then fails verification against
// the still-stale version on PATH.
func TestInstalledPrefixPrefersPathInstall(t *testing.T) {
	if runtime.GOOS == osWindows {
		t.Skip("unix npm layout")
	}
	t.Setenv("HOME", t.TempDir()) // no recorded state: exercise the detection fallback
	pathPrefix := t.TempDir()
	launcher := filepath.Join(pathPrefix, "lib", "node_modules", "@byteplus-supabase", "cli", "bin", "cli.js")
	require.NoError(t, os.MkdirAll(filepath.Dir(launcher), 0o755))
	require.NoError(t, os.WriteFile(launcher, []byte("#!/usr/bin/env node\n"), 0o755))

	// npm links its bin dir entries at <prefix>/bin/<name> -> ../lib/node_modules/...
	binDir := filepath.Join(pathPrefix, "bin")
	require.NoError(t, os.MkdirAll(binDir, 0o755))
	require.NoError(t, os.Symlink(launcher, filepath.Join(binDir, binName)))

	t.Setenv("PATH", binDir)

	// Symlinks are followed when resolving the launcher (on macOS /var itself is
	// one), so compare against the real path.
	wantPrefix, err := filepath.EvalSymlinks(pathPrefix)
	require.NoError(t, err)

	// A running binary in a completely different prefix must not win.
	otherExe := filepath.Join(t.TempDir(), "lib", "node_modules", "@byteplus-supabase", "cli-darwin-arm64", "bin", binName)
	assert.Equal(t, wantPrefix, installedPrefix(otherExe))

	// With nothing on PATH, fall back to the prefix of the running binary.
	t.Setenv("PATH", "")
	assert.Equal(t, npmPrefixFor(otherExe), installedPrefix(otherExe))
	assert.NotEmpty(t, installedPrefix(otherExe))
}

func TestRunNpmInstallPinsPrefix(t *testing.T) {
	if runtime.GOOS == osWindows {
		t.Skip("shell stub")
	}
	binDir := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	stub := "#!/bin/sh\n{ printf '%s\\n' \"$@\"; pwd; } > " + log + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "npm"), []byte(stub), 0o755))
	t.Setenv("PATH", binDir)

	res := newUpdater().runNpmInstall(context.Background(), "0.2.3", "/home/u/npm")
	require.NoError(t, res.err, res.combined())

	recorded, err := os.ReadFile(log)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(recorded)), "\n")
	cwd, args := lines[len(lines)-1], lines[:len(lines)-1]
	assert.Equal(t, []string{
		"install", "-g", "@byteplus-supabase/cli@0.2.3",
		"--registry", "https://registry.npmjs.org",
		"--prefix", "/home/u/npm",
	}, args)
	// A .npmrc in the invocation directory is read as project config, where npm
	// refuses `prefix` and aborts the whole config load, so the install has to
	// run from a neutral directory.
	realTmp, err := filepath.EvalSymlinks(os.TempDir())
	require.NoError(t, err)
	realCwd, err := filepath.EvalSymlinks(cwd)
	require.NoError(t, err)
	assert.Equal(t, realTmp, realCwd)
}

func TestRunNpmInstallUsesNeutralCwdWithoutPrefix(t *testing.T) {
	if runtime.GOOS == osWindows {
		t.Skip("shell stub")
	}
	binDir := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	stub := "#!/bin/sh\n{ printf '%s\\n' \"$@\"; pwd; } > " + log + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "npm"), []byte(stub), 0o755))
	t.Setenv("PATH", binDir)

	res := newUpdater().runNpmInstall(context.Background(), "0.2.3", "")
	require.NoError(t, res.err, res.combined())

	recorded, err := os.ReadFile(log)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(recorded)), "\n")
	cwd, args := lines[len(lines)-1], lines[:len(lines)-1]
	assert.Equal(t, []string{
		"install", "-g", "@byteplus-supabase/cli@0.2.3",
		"--registry", "https://registry.npmjs.org",
	}, args)
	realTmp, err := filepath.EvalSymlinks(os.TempDir())
	require.NoError(t, err)
	realCwd, err := filepath.EvalSymlinks(cwd)
	require.NoError(t, err)
	assert.Equal(t, realTmp, realCwd)
}

func TestManualInstallCommand(t *testing.T) {
	assert.Equal(t,
		"npm install -g @byteplus-supabase/cli@0.2.3 --registry https://registry.npmjs.org",
		manualInstallCommand("v0.2.3", ""))
	// With a prefix detected, the copy-pasteable command has to carry it too,
	// otherwise it reinstalls into npm's default prefix and the version on PATH
	// stays stale.
	assert.Equal(t,
		"npm install -g @byteplus-supabase/cli@0.2.3 --registry https://registry.npmjs.org --prefix /home/u/npm",
		manualInstallCommand("v0.2.3", "/home/u/npm"))
}
