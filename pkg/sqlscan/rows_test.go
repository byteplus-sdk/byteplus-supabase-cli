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

package sqlscan

import (
	"database/sql"
	"database/sql/driver"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fake driver below serves result sets registered under a DSN, so the
// mapping rules can be exercised without a Postgres server.
type fakeResult struct {
	columns []string
	rows    [][]driver.Value
}

var fakeResults = map[string]fakeResult{}

type fakeDriver struct{}

func (fakeDriver) Open(dsn string) (driver.Conn, error) { return fakeConn{dsn: dsn}, nil }

type fakeConn struct{ dsn string }

func (c fakeConn) Prepare(query string) (driver.Stmt, error) { return fakeStmt{dsn: c.dsn}, nil }
func (fakeConn) Close() error                                { return nil }
func (fakeConn) Begin() (driver.Tx, error)                   { return nil, io.EOF }

type fakeStmt struct{ dsn string }

func (fakeStmt) Close() error  { return nil }
func (fakeStmt) NumInput() int { return 0 }
func (fakeStmt) Exec(args []driver.Value) (driver.Result, error) {
	return nil, io.EOF
}
func (s fakeStmt) Query(args []driver.Value) (driver.Rows, error) {
	res := fakeResults[s.dsn]
	return &fakeRows{result: res}, nil
}

type fakeRows struct {
	result fakeResult
	pos    int
}

func (r *fakeRows) Columns() []string { return r.result.columns }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.pos >= len(r.result.rows) {
		return io.EOF
	}
	copy(dest, r.result.rows[r.pos])
	r.pos++
	return nil
}

func init() {
	sql.Register("sqlscan_fake", fakeDriver{})
}

// query registers a result set and returns the rows for it.
func query(t *testing.T, dsn string, columns []string, rows [][]driver.Value) *sql.Rows {
	t.Helper()
	fakeResults[dsn] = fakeResult{columns: columns, rows: rows}
	db, err := sql.Open("sqlscan_fake", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	result, err := db.Query("select 1")
	require.NoError(t, err)
	return result
}

type basicResult struct {
	Name  string
	Count int64
	Ratio float64
	Ok    bool
}

func TestCollectRows(t *testing.T) {
	t.Run("maps columns to fields by name", func(t *testing.T) {
		rows := query(t, "basic",
			[]string{"Name", "Count", "Ratio", "Ok"},
			[][]driver.Value{
				{"public", int64(3), 0.5, true},
				{"auth", int64(7), 1.5, false},
			})

		result, err := CollectRows[basicResult](rows)

		assert.NoError(t, err)
		assert.Equal(t, []basicResult{
			{Name: "public", Count: 3, Ratio: 0.5, Ok: true},
			{Name: "auth", Count: 7, Ratio: 1.5, Ok: false},
		}, result)
	})

	t.Run("matches column names case insensitively", func(t *testing.T) {
		rows := query(t, "case",
			[]string{"name", "COUNT", "ratio", "ok"},
			[][]driver.Value{{"public", int64(1), 0.25, true}})

		result, err := CollectRows[basicResult](rows)

		assert.NoError(t, err)
		assert.Equal(t, []basicResult{{Name: "public", Count: 1, Ratio: 0.25, Ok: true}}, result)
	})

	t.Run("returns empty slice on no rows", func(t *testing.T) {
		rows := query(t, "empty", []string{"Name", "Count", "Ratio", "Ok"}, nil)

		result, err := CollectRows[basicResult](rows)

		assert.NoError(t, err)
		assert.Equal(t, []basicResult{}, result)
	})
}

type taggedResult struct {
	Size    string `db:"database_size"`
	Ignored string `db:"-"`
}

func TestCollectRowsTags(t *testing.T) {
	t.Run("honours db tag and skips ignored fields", func(t *testing.T) {
		rows := query(t, "tagged",
			[]string{"database_size"},
			[][]driver.Value{{"8GB"}})

		result, err := CollectRows[taggedResult](rows)

		assert.NoError(t, err)
		assert.Equal(t, []taggedResult{{Size: "8GB"}}, result)
	})
}

type embeddedInner struct {
	Inner string
}

type embeddedResult struct {
	embeddedInner
	Outer string
}

func TestCollectRowsEmbedded(t *testing.T) {
	t.Run("flattens anonymous embedded structs", func(t *testing.T) {
		rows := query(t, "embedded",
			[]string{"Inner", "Outer"},
			[][]driver.Value{{"a", "b"}})

		result, err := CollectRows[embeddedResult](rows)

		assert.NoError(t, err)
		assert.Equal(t, []embeddedResult{{embeddedInner: embeddedInner{Inner: "a"}, Outer: "b"}}, result)
	})
}

func TestCollectRowsMismatch(t *testing.T) {
	t.Run("throws error on missing column", func(t *testing.T) {
		rows := query(t, "missing",
			[]string{"Name", "Count", "Ratio"},
			[][]driver.Value{{"public", int64(1), 0.5}})

		_, err := CollectRows[basicResult](rows)

		assert.ErrorContains(t, err, "cannot find field Ok in returned row")
	})

	t.Run("throws error on extra column", func(t *testing.T) {
		rows := query(t, "extra",
			[]string{"Name", "Count", "Ratio", "Ok", "Surplus"},
			[][]driver.Value{{"public", int64(1), 0.5, true, "x"}})

		_, err := CollectRows[basicResult](rows)

		assert.ErrorContains(t, err, "struct doesn't have corresponding row field Surplus")
	})

	t.Run("throws error on non pointer dst", func(t *testing.T) {
		rows := query(t, "ptr", []string{"Name"}, [][]driver.Value{{"public"}})
		defer rows.Close()
		require.True(t, rows.Next())

		err := ScanRowToStruct(rows, basicResult{})

		assert.ErrorContains(t, err, "dst not a pointer")
	})
}

func TestCollectStrings(t *testing.T) {
	t.Run("collects single column", func(t *testing.T) {
		rows := query(t, "strings",
			[]string{"version"},
			[][]driver.Value{{"20240101000000"}, {"20240102000000"}})

		result, err := CollectStrings(rows)

		assert.NoError(t, err)
		assert.Equal(t, []string{"20240101000000", "20240102000000"}, result)
	})
}
