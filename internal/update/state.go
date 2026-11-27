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
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
)

const installStateFileName = "install-state.json"

const sourceUpdate = "update"

// InstallState records the npm global prefix discovered after an update.
type InstallState struct {
	Prefix    string `json:"prefix"`
	Bin       string `json:"bin,omitempty"`
	Source    string `json:"source"`
	Version   string `json:"version,omitempty"`
	UpdatedAt string `json:"updated_at"`
}

// installStatePath returns the config/install-state.json path.
func installStatePath() (string, error) {
	return utils.GlobalConfigPath(installStateFileName)
}

// readInstallState loads the recorded install location. The bool is false when
// no state file exists yet (installed before this was recorded, or by plain
// `npm install -g`); a non-nil error means the file exists but is unusable.
func readInstallState() (*InstallState, bool, error) {
	path, err := installStatePath()
	if err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // path derived from $HOME, not user input
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	var state InstallState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, false, err
	}
	return &state, true, nil
}

// writeInstallState persists the install location under config/.
func writeInstallState(state InstallState) error {
	path, err := installStatePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// recordInstall refreshes the discovered npm prefix after a successful update.
func recordInstall(prefix, bin, version string) {
	if prefix == "" {
		return
	}
	_ = writeInstallState(InstallState{
		Prefix:    prefix,
		Bin:       bin,
		Source:    sourceUpdate,
		Version:   version,
		UpdatedAt: time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	})
}

// recordedPrefix returns the persisted install prefix, if it still holds the
// CLI package.
func recordedPrefix() string {
	st, ok, err := readInstallState()
	if err != nil || !ok || !prefixHasPackage(st.Prefix) {
		return ""
	}
	return st.Prefix
}

// prefixHasPackage reports whether prefix still holds the CLI package. A
// recorded path can go stale (prefix deleted, install moved or reinstalled
// elsewhere); when it has, detection from PATH is the better answer than
// resurrecting a tree nobody runs.
func prefixHasPackage(prefix string) bool {
	if prefix == "" {
		return false
	}
	nodeModules := "node_modules"
	if !isWindows() {
		nodeModules = filepath.Join("lib", nodeModules)
	}
	_, err := os.Stat(filepath.Join(prefix, nodeModules, filepath.FromSlash(npmPackage), "package.json"))
	return err == nil
}
