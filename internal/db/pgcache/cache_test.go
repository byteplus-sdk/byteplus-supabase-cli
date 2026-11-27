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

package pgcache

import (
	"path/filepath"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveMigrationCatalogPathUsesLatestTimestamp(t *testing.T) {
	fsys := afero.NewMemMapFs()
	temp := filepath.Join(utils.TempDir, "pgdelta")
	require.NoError(t, fsys.MkdirAll(temp, 0755))
	require.NoError(t, afero.WriteFile(fsys, filepath.Join(temp, "catalog-local-migrations-abc-1000.json"), []byte("{}"), 0644))
	require.NoError(t, afero.WriteFile(fsys, filepath.Join(temp, "catalog-local-migrations-abc-2000.json"), []byte("{}"), 0644))

	path, ok, err := ResolveMigrationCatalogPath(fsys, "abc", "local")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, filepath.Join(temp, "catalog-local-migrations-abc-2000.json"), path)
}

func TestCleanupOldMigrationCatalogsKeepsLatestTwo(t *testing.T) {
	fsys := afero.NewMemMapFs()
	temp := filepath.Join(utils.TempDir, "pgdelta")
	require.NoError(t, fsys.MkdirAll(temp, 0755))
	require.NoError(t, afero.WriteFile(fsys, filepath.Join(temp, "catalog-local-migrations-a-1000.json"), []byte("{}"), 0644))
	require.NoError(t, afero.WriteFile(fsys, filepath.Join(temp, "catalog-local-migrations-b-2000.json"), []byte("{}"), 0644))
	require.NoError(t, afero.WriteFile(fsys, filepath.Join(temp, "catalog-local-migrations-c-3000.json"), []byte("{}"), 0644))

	require.NoError(t, CleanupOldMigrationCatalogs(fsys, "local"))

	ok, err := afero.Exists(fsys, filepath.Join(temp, "catalog-local-migrations-a-1000.json"))
	require.NoError(t, err)
	assert.False(t, ok)

	ok, err = afero.Exists(fsys, filepath.Join(temp, "catalog-local-migrations-b-2000.json"))
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = afero.Exists(fsys, filepath.Join(temp, "catalog-local-migrations-c-3000.json"))
	require.NoError(t, err)
	assert.True(t, ok)
}
