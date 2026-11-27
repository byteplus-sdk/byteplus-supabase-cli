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

package pages

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadSourceArchivePacksDirectoryDeterministically(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, fsys.MkdirAll("app/assets", 0o755))
	require.NoError(t, afero.WriteFile(fsys, "app/index.html", []byte("hello"), 0o644))
	require.NoError(t, afero.WriteFile(fsys, "app/assets/app.js", []byte("js"), 0o644))

	first, err := ReadSourceArchive(fsys, "app")
	require.NoError(t, err)
	second, err := ReadSourceArchive(fsys, "app")
	require.NoError(t, err)
	assert.Equal(t, first, second)

	reader, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	require.NoError(t, err)
	require.Len(t, reader.File, 2)
	assert.Equal(t, "assets/app.js", reader.File[0].Name)
	assert.Equal(t, "index.html", reader.File[1].Name)
	contents := map[string]string{}
	for _, file := range reader.File {
		source, openErr := file.Open()
		require.NoError(t, openErr)
		data, readErr := io.ReadAll(source)
		require.NoError(t, readErr)
		require.NoError(t, source.Close())
		contents[file.Name] = string(data)
	}
	assert.Equal(t, map[string]string{"assets/app.js": "js", "index.html": "hello"}, contents)
}

func TestReadSourceArchivePassesValidZipThrough(t *testing.T) {
	fsys := afero.NewMemMapFs()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	file, err := writer.Create("index.html")
	require.NoError(t, err)
	_, err = file.Write([]byte("hello"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	require.NoError(t, afero.WriteFile(fsys, "site.zip", archive.Bytes(), 0o644))

	actual, err := ReadSourceArchive(fsys, "site.zip")
	require.NoError(t, err)
	assert.Equal(t, archive.Bytes(), actual)
}

func TestReadSourceArchiveOmitsLocalAndSecretDirectories(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, fsys.MkdirAll("app/.git", 0o755))
	require.NoError(t, fsys.MkdirAll("app/node_modules/pkg", 0o755))
	require.NoError(t, afero.WriteFile(fsys, "app/index.html", []byte("hello"), 0o644))
	require.NoError(t, afero.WriteFile(fsys, "app/.env", []byte("SECRET=value"), 0o600))
	require.NoError(t, afero.WriteFile(fsys, "app/.env.example", []byte("SECRET="), 0o644))
	require.NoError(t, afero.WriteFile(fsys, "app/.git/config", []byte("git"), 0o644))
	require.NoError(t, afero.WriteFile(fsys, "app/node_modules/pkg/index.js", []byte("dependency"), 0o644))

	data, err := ReadSourceArchive(fsys, "app")
	require.NoError(t, err)
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	names := make([]string, 0, len(reader.File))
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	assert.Equal(t, []string{".env.example", "index.html"}, names)
}

func TestReadSourceArchiveRejectsUnsafeZipPath(t *testing.T) {
	fsys := afero.NewMemMapFs()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	file, err := writer.Create("../secret.txt")
	require.NoError(t, err)
	_, err = file.Write([]byte("secret"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	require.NoError(t, afero.WriteFile(fsys, "unsafe.zip", archive.Bytes(), 0o644))

	_, err = ReadSourceArchive(fsys, "unsafe.zip")
	require.Error(t, err)
	assert.ErrorContains(t, err, "unsafe path")
}

func TestReadSourceArchiveRejectsSymlinks(t *testing.T) {
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "outside.txt"), []byte("secret"), 0o644))
	source := filepath.Join(directory, "site")
	require.NoError(t, os.Mkdir(source, 0o755))
	require.NoError(t, os.Symlink(filepath.Join(directory, "outside.txt"), filepath.Join(source, "link.txt")))

	_, err := ReadSourceArchive(afero.NewOsFs(), source)
	require.Error(t, err)
	assert.ErrorContains(t, err, "symlink")
}

func TestReadSourceArchiveRejectsEmptyAndInvalidInputs(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, fsys.Mkdir("empty", 0o755))
	require.NoError(t, afero.WriteFile(fsys, "source.txt", []byte("not zip"), 0o644))
	require.NoError(t, afero.WriteFile(fsys, "bad.zip", []byte("not zip"), 0o644))
	var emptyArchive bytes.Buffer
	emptyWriter := zip.NewWriter(&emptyArchive)
	require.NoError(t, emptyWriter.Close())
	require.NoError(t, afero.WriteFile(fsys, "empty.zip", emptyArchive.Bytes(), 0o644))

	for _, source := range []string{"", "empty", "source.txt", "bad.zip", "empty.zip"} {
		_, err := ReadSourceArchive(fsys, source)
		require.Error(t, err, source)
	}
}
