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

package utils

import (
	"os"
	"path/filepath"

	"github.com/go-errors/errors"
)

// GlobalConfigDirName is the single per-user runtime data directory for this
// CLI. User configuration and credentials live under ConfigDirName; disposable
// downloaded assets live under CacheDirName.
//
// It is branded ".byteplus-supabase" rather than the upstream ".supabase" on
// purpose: this fork can be installed side by side with the upstream
// byted-supabase-cli, and a shared ".supabase" would make the two clobber each
// other's credentials and state. The login JWT itself is kept out of this
// directory entirely — the BytePlus Auth SDK owns it in its own store — so the
// files here are secondary state that is safe to isolate per CLI installation.
const GlobalConfigDirName = ".byteplus-supabase"
const ConfigDirName = "config"
const CacheDirName = "cache"

// GlobalConfigDir returns the absolute path of the per-user global config
// directory.
func GlobalConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errors.Errorf("failed to get $HOME directory: %w", err)
	}
	return filepath.Join(home, GlobalConfigDirName), nil
}

// GlobalConfigPath joins name onto the user's config directory.
func GlobalConfigPath(name string) (string, error) {
	dir, err := GlobalConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigDirName, name), nil
}

// GlobalCachePath joins name onto the user's disposable cache directory.
func GlobalCachePath(name string) (string, error) {
	dir, err := GlobalConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, CacheDirName, name), nil
}
