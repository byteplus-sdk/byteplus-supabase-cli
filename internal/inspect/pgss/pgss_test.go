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

package pgss

import (
	"strings"
	"testing"

	"github.com/go-errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestRequires(t *testing.T) {
	assert.True(t, Requires("SELECT * FROM extensions.pg_stat_statements"))
	assert.True(t, Requires("... FROM extensions.pg_stat_statements_info)"))
	assert.False(t, Requires("SELECT * FROM pg_stat_activity"))
}

func TestQualify(t *testing.T) {
	t.Run("rewrites both relations to the resolved schema", func(t *testing.T) {
		query := "FROM extensions.pg_stat_statements s ... extensions.pg_stat_statements_info"

		got := Qualify(query, "public")

		assert.Equal(t, `FROM "public".pg_stat_statements s ... "public".pg_stat_statements_info`, got)
		assert.NotContains(t, got, "extensions.")
	})

	t.Run("quotes a non-default schema name", func(t *testing.T) {
		got := Qualify("FROM extensions.pg_stat_statements", "My Schema")

		assert.Contains(t, got, `"My Schema".pg_stat_statements`)
	})
}

func TestDisableStatsReset(t *testing.T) {
	t.Run("drops db-stats' only dependency on the extension", func(t *testing.T) {
		query := "COALESCE(" + statsResetExpr + ", 'N/A') AS time_since_stats_reset"

		got := DisableStatsReset(query)

		assert.Equal(t, "COALESCE(NULL, 'N/A') AS time_since_stats_reset", got)
		assert.False(t, Requires(got))
	})
}

func TestPrepare(t *testing.T) {
	const source = "SELECT ... FROM extensions.pg_stat_statements s" // reads the extension as data
	const info = "COALESCE(" + statsResetExpr + ", 'N/A')"           // reads only the reset time
	const plain = "SELECT count(*) FROM pg_stat_activity"            // does not read the extension

	t.Run("leaves a query that does not read the extension alone", func(t *testing.T) {
		got, ok := Prepare(plain, "extensions", nil)

		assert.True(t, ok)
		assert.Equal(t, plain, got)
	})

	t.Run("qualifies the schema when the extension is enabled", func(t *testing.T) {
		got, ok := Prepare(source, "public", nil)

		assert.True(t, ok)
		assert.Contains(t, got, `"public".pg_stat_statements`)
	})

	t.Run("degrades db-stats when the extension is disabled", func(t *testing.T) {
		got, ok := Prepare(info, "", ErrNotEnabled)

		assert.True(t, ok)
		assert.False(t, Requires(got))
	})

	t.Run("skips a data-source query when the extension is disabled", func(t *testing.T) {
		_, ok := Prepare(source, "", ErrNotEnabled)

		assert.False(t, ok)
	})

	t.Run("skips on any other resolution failure", func(t *testing.T) {
		_, ok := Prepare(source, "", errors.New("connection refused"))

		assert.False(t, ok)
	})
}

func TestErrNotEnabled(t *testing.T) {
	// The message names the extension and the exact statement that enables it.
	assert.Contains(t, ErrNotEnabled.Error(), "CREATE EXTENSION pg_stat_statements")
	assert.True(t, strings.Contains(ErrNotEnabled.Error(), "not enabled"))
}
