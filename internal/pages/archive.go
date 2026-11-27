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
	pathpkg "path"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

var deterministicZipTime = time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)

// ReadSourceArchive accepts either an existing zip or a source directory. A
// directory is packed deterministically and never follows symlinks, which
// prevents files outside the selected source tree from entering an upload.
func ReadSourceArchive(fsys afero.Fs, source string) ([]byte, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, errors.New("Pages source path cannot be empty")
	}
	source = filepath.Clean(source)
	info, err := fsys.Stat(source)
	if err != nil {
		return nil, errors.Errorf("failed to inspect Pages source %s: %w", source, err)
	}
	if !info.IsDir() {
		if !strings.EqualFold(filepath.Ext(source), ".zip") {
			return nil, errors.Errorf("Pages source file must be a .zip archive: %s", source)
		}
		data, err := afero.ReadFile(fsys, source)
		if err != nil {
			return nil, errors.Errorf("failed to read Pages archive %s: %w", source, err)
		}
		if err := validateZipArchive(source, data); err != nil {
			return nil, err
		}
		return data, nil
	}

	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	files := 0
	err = afero.Walk(fsys, source, func(path string, itemInfo os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if itemInfo.Mode()&os.ModeSymlink != 0 {
			return errors.Errorf("Pages source contains a symlink, which is not allowed: %s", path)
		}
		if path != source && shouldSkipPagesSource(itemInfo) {
			if itemInfo.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if itemInfo.IsDir() {
			return nil
		}
		if !itemInfo.Mode().IsRegular() {
			return errors.Errorf("Pages source contains a non-regular file: %s", path)
		}
		if err := addFileToArchive(archive, fsys, source, path, itemInfo); err != nil {
			return err
		}
		files++
		return nil
	})
	if err != nil {
		_ = archive.Close()
		return nil, err
	}
	if files == 0 {
		_ = archive.Close()
		return nil, errors.Errorf("Pages source directory is empty: %s", source)
	}
	if err := archive.Close(); err != nil {
		return nil, errors.Errorf("failed to finalize Pages archive: %w", err)
	}
	return buffer.Bytes(), nil
}

func shouldSkipPagesSource(info os.FileInfo) bool {
	name := info.Name()
	if info.IsDir() {
		return name == ".git" || name == "node_modules"
	}
	if name == ".env.example" || name == ".env.sample" {
		return false
	}
	return name == ".env" || strings.HasPrefix(name, ".env.")
}

func validateZipArchive(path string, data []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return errors.Errorf("invalid Pages zip archive %s: %w", path, err)
	}
	regularFiles := 0
	for _, file := range reader.File {
		name := strings.ReplaceAll(file.Name, "\\", "/")
		cleaned := pathpkg.Clean(name)
		firstSegment, _, _ := strings.Cut(cleaned, "/")
		if name == "" || pathpkg.IsAbs(name) || strings.Contains(firstSegment, ":") || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return errors.Errorf("Pages zip archive contains an unsafe path: %s", file.Name)
		}
		if file.Mode()&os.ModeSymlink != 0 {
			return errors.Errorf("Pages zip archive contains a symlink, which is not allowed: %s", file.Name)
		}
		if file.FileInfo().IsDir() {
			continue
		}
		if !file.Mode().IsRegular() {
			return errors.Errorf("Pages zip archive contains a non-regular file: %s", file.Name)
		}
		regularFiles++
	}
	if regularFiles == 0 {
		return errors.Errorf("Pages zip archive contains no files: %s", path)
	}
	return nil
}

func addFileToArchive(archive *zip.Writer, fsys afero.Fs, root, path string, info os.FileInfo) error {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return errors.Errorf("failed to resolve Pages archive path %s: %w", path, err)
	}
	if relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return errors.Errorf("invalid Pages archive path outside source directory: %s", path)
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return errors.Errorf("failed to create Pages archive header for %s: %w", path, err)
	}
	header.Name = filepath.ToSlash(relative)
	header.Method = zip.Deflate
	header.SetModTime(deterministicZipTime)
	destination, err := archive.CreateHeader(header)
	if err != nil {
		return errors.Errorf("failed to add %s to Pages archive: %w", path, err)
	}
	source, err := fsys.Open(path)
	if err != nil {
		return errors.Errorf("failed to open Pages source file %s: %w", path, err)
	}
	_, copyErr := io.Copy(destination, source)
	closeErr := source.Close()
	if copyErr != nil {
		return errors.Errorf("failed to archive Pages source file %s: %w", path, copyErr)
	}
	if closeErr != nil {
		return errors.Errorf("failed to close Pages source file %s: %w", path, closeErr)
	}
	return nil
}
