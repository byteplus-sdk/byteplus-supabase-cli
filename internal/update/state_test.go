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
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakePrefix builds an npm prefix tree holding the CLI package, as npm lays it
// out, and returns the prefix.
func fakePrefix(t *testing.T) string {
	t.Helper()
	prefix := t.TempDir()
	pkg := filepath.Join(prefix, "lib", "node_modules", "@byteplus-supabase", "cli")
	require.NoError(t, os.MkdirAll(pkg, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pkg, "package.json"), []byte(`{"version":"0.2.3"}`), 0o644))
	return prefix
}

// linkOnPath puts a launcher for prefix on PATH the way npm does, so detection
// has something to find.
func linkOnPath(t *testing.T, prefix string) {
	t.Helper()
	launcher := filepath.Join(prefix, "lib", "node_modules", "@byteplus-supabase", "cli", "bin", "cli.js")
	require.NoError(t, os.MkdirAll(filepath.Dir(launcher), 0o755))
	require.NoError(t, os.WriteFile(launcher, []byte("#!/usr/bin/env node\n"), 0o755))
	binDir := filepath.Join(prefix, "bin")
	require.NoError(t, os.MkdirAll(binDir, 0o755))
	require.NoError(t, os.Symlink(launcher, filepath.Join(binDir, binName)))
	t.Setenv("PATH", binDir)
}

// The point of persisting the install location: the recorded prefix decides
// where the upgrade goes, with no detection and nothing for the user to see.
func TestInstalledPrefixUsesRecordedState(t *testing.T) {
	if runtime.GOOS == osWindows {
		t.Skip("unix npm layout")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)

	recorded := fakePrefix(t)
	other := fakePrefix(t)
	linkOnPath(t, other) // a different install on PATH must not win

	require.NoError(t, writeInstallState(InstallState{Prefix: recorded, Source: sourceUpdate}))
	assert.Equal(t, recorded, installedPrefix(""))
}

// A recorded path can go stale — prefix deleted, or the CLI reinstalled
// elsewhere. Detection is then the better answer than reviving a dead tree.
func TestInstalledPrefixIgnoresStaleState(t *testing.T) {
	if runtime.GOOS == osWindows {
		t.Skip("unix npm layout")
	}
	t.Setenv("HOME", t.TempDir())

	live := fakePrefix(t)
	linkOnPath(t, live)
	wantLive, err := filepath.EvalSymlinks(live)
	require.NoError(t, err)

	gone := filepath.Join(t.TempDir(), "deleted-prefix")
	require.NoError(t, writeInstallState(InstallState{Prefix: gone, Source: sourceUpdate}))

	assert.Equal(t, wantLive, installedPrefix(""))
}

func TestInstalledPrefixWithoutState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	assert.Empty(t, recordedPrefix())
}

// Upgrading in place does not change who owns the prefix, so an install made by
// the bundled installer keeps that source (and with it the short `npx ... install`
// repair hint) after the CLI updates itself.
func TestRecordInstallPreservesSource(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	require.NoError(t, writeInstallState(InstallState{
		Prefix: "/old", Source: sourceUpdate, Version: "0.2.2",
	}))
	recordInstall("/new", "/new/bin/byteplus-supabase-cli", "0.2.3")

	data, err := os.ReadFile(filepath.Join(home, utils.GlobalConfigDirName, utils.ConfigDirName, installStateFileName))
	require.NoError(t, err)
	var st InstallState
	require.NoError(t, json.Unmarshal(data, &st))
	assert.Equal(t, "/new", st.Prefix)
	assert.Equal(t, "/new/bin/byteplus-supabase-cli", st.Bin)
	assert.Equal(t, sourceUpdate, st.Source)
	assert.Equal(t, "0.2.3", st.Version)
	assert.NotEmpty(t, st.UpdatedAt)

	// An install with no recorded owner is attributed to the update itself.
	require.NoError(t, os.Remove(filepath.Join(home, utils.GlobalConfigDirName, utils.ConfigDirName, installStateFileName)))
	recordInstall("/new", "", "0.2.3")
	st2, ok, err := readInstallState()
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, sourceUpdate, st2.Source)

	// Nothing to record without a prefix: npm's default is not a location we can
	// claim to know.
	require.NoError(t, os.Remove(filepath.Join(home, utils.GlobalConfigDirName, utils.ConfigDirName, installStateFileName)))
	recordInstall("", "", "0.2.3")
	_, ok, err = readInstallState()
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestReinstallCommand(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// An explicitly detected npm prefix is included in the repair command.
	assert.Equal(t,
		"npm install -g @byteplus-supabase/cli@0.2.3 --registry https://registry.npmjs.org --prefix /opt/npm",
		reinstallCommand("v0.2.3", "/opt/npm"))

	assert.Equal(t,
		"npm install -g @byteplus-supabase/cli@0.2.3 --registry https://registry.npmjs.org",
		reinstallCommand("v0.2.3", ""))

	assert.Equal(t,
		"npm install -g @byteplus-supabase/cli@0.2.3 --registry https://registry.npmjs.org --prefix /home/u/npm",
		reinstallCommand("v0.2.3", "/home/u/npm"))
}
