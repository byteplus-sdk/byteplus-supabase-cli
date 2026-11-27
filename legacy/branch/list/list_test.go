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

package list

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListCommand(t *testing.T) {
	t.Run("lists all branches", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		require.NoError(t, afero.WriteFile(fsys, utils.CurrBranchPath, []byte("main"), 0644))
		base := filepath.Dir(utils.CurrBranchPath)
		require.NoError(t, fsys.Mkdir(filepath.Join(base, "main"), 0755))
		require.NoError(t, fsys.Mkdir(filepath.Join(base, "test"), 0755))
		// Run test
		var out bytes.Buffer
		require.NoError(t, Run(fsys, &out))
		// Validate output
		lines := strings.Split(out.String(), "\n")
		assert.ElementsMatch(t, []string{
			"* main",
			"  test",
			"",
		}, lines)
	})

	t.Run("lists without current branch", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		base := filepath.Dir(utils.CurrBranchPath)
		require.NoError(t, fsys.Mkdir(filepath.Join(base, "main"), 0755))
		require.NoError(t, fsys.Mkdir(filepath.Join(base, "test"), 0755))
		// Run test
		var out bytes.Buffer
		require.NoError(t, Run(fsys, &out))
		// Validate output
		lines := strings.Split(out.String(), "\n")
		assert.ElementsMatch(t, []string{
			"  main",
			"  test",
			"",
		}, lines)
	})

	t.Run("lists uninitialized branch", func(t *testing.T) {
		require.NoError(t, Run(afero.NewMemMapFs(), io.Discard))
	})

	t.Run("throws error on unreadable directory", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		_, err := fsys.Create(filepath.Dir(utils.CurrBranchPath))
		require.NoError(t, err)
		// Run test
		require.Error(t, Run(fsys, io.Discard))
	})
}
