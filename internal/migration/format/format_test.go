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

package format

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed testdata
var testdata embed.FS

func TestWriteStructured(t *testing.T) {
	testCases, err := testdata.ReadDir("testdata")
	require.NoError(t, err)

	for _, tc := range testCases {
		testName := fmt.Sprintf("formats %s statements", tc.Name())
		testFs := afero.NewBasePathFs(
			afero.FromIOFS{FS: testdata},
			path.Join("testdata", tc.Name()),
		)
		const dumpPath = "dump.sql"

		t.Run(testName, func(t *testing.T) {
			sql, err := testFs.Open(dumpPath)
			require.NoError(t, err)
			defer sql.Close()
			// Setup in-memory fs
			fsys := afero.NewMemMapFs()
			// Run test
			err = WriteStructuredSchemas(context.Background(), sql, fsys)
			// Check error
			assert.NoError(t, err)
			err = afero.Walk(testFs, ".", func(fp string, info fs.FileInfo, err error) error {
				if err != nil || info.IsDir() || info.Name() == dumpPath {
					return err
				}
				expected, err := afero.ReadFile(testFs, fp)
				assert.NoError(t, err)
				actual, _ := afero.ReadFile(fsys, path.Join(utils.SupabaseDirPath, fp))
				assert.Equal(t, string(expected), string(actual), fp)
				return nil
			})
			assert.NoError(t, err)
		})
	}
}

func TestAppendConfig(t *testing.T) {
	t.Run("replaces config inline", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		assert.NoError(t, utils.WriteConfig(fsys, false))
		// Run test
		utils.Config.Db.Migrations.SchemaPaths = []string{
			getSchemaPath("public"),
		}
		err := appendConfig(fsys)
		// Check error
		assert.NoError(t, err)
		data, err := afero.ReadFile(fsys, utils.ConfigPath)
		assert.NoError(t, err)
		assert.True(t, strings.Contains(string(data), `
schema_paths = [
  "schemas/public/schema.sql",
]
`))
		assert.True(t, strings.Contains(
			strings.TrimSpace(string(data)),
			`# format_options =`,
		))
	})

	t.Run("appends config file", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Run test
		utils.Config.Db.Migrations.SchemaPaths = []string{
			getSchemaPath("public"),
		}
		err := appendConfig(fsys)
		// Check error
		assert.NoError(t, err)
		data, err := afero.ReadFile(fsys, utils.ConfigPath)
		assert.NoError(t, err)
		assert.Equal(t, `
[db.migrations]
schema_paths = [
  "schemas/public/schema.sql",
]
`, string(data))
	})
}
