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

package new

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(migrationName string, stdin afero.File, fsys afero.Fs) error {
	path := GetMigrationPath(utils.GetCurrentTimestamp(), migrationName)
	if err := utils.MkdirIfNotExistFS(fsys, filepath.Dir(path)); err != nil {
		return err
	}
	f, err := fsys.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return errors.Errorf("failed to open migration file: %w", err)
	}
	defer func() {
		fmt.Println("Created new migration at " + utils.Bold(path))
		// File descriptor will always be closed when process quits
		_ = f.Close()
	}()
	return CopyStdinIfExists(stdin, f)
}

func GetMigrationPath(timestamp, name string) string {
	fullName := fmt.Sprintf("%s_%s.sql", timestamp, name)
	return filepath.Join(utils.MigrationsDir, fullName)
}

func CopyStdinIfExists(stdin afero.File, dst io.Writer) error {
	if fi, err := stdin.Stat(); err != nil {
		return errors.Errorf("failed to initialise stdin: %w", err)
	} else if (fi.Mode() & os.ModeCharDevice) == 0 {
		// Ref: https://stackoverflow.com/a/26567513
		if _, err := io.Copy(dst, stdin); err != nil {
			return errors.Errorf("failed to copy from stdin: %w", err)
		}
	}
	return nil
}
