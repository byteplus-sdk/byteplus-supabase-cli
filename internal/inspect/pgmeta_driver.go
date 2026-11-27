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

package inspect

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
)

type pgMetaConnector struct {
	access byteplus.PgMetaAccess
}

type pgMetaConn struct {
	access byteplus.PgMetaAccess
}

type pgMetaRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func OpenSupabaseDB(ctx context.Context, access byteplus.PgMetaAccess) (*sql.DB, error) {
	_ = ctx
	return sql.OpenDB(&pgMetaConnector{access: access}), nil
}

func (c *pgMetaConnector) Connect(context.Context) (driver.Conn, error) {
	return &pgMetaConn{access: c.access}, nil
}

func (*pgMetaConnector) Driver() driver.Driver { return pgMetaDriver{} }

type pgMetaDriver struct{}

func (pgMetaDriver) Open(string) (driver.Conn, error) {
	return nil, fmt.Errorf("pg-meta driver requires a branch access connector")
}

func (c *pgMetaConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *pgMetaConn) Close() error                        { return nil }
func (c *pgMetaConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (*pgMetaConn) CheckNamedValue(value *driver.NamedValue) error {
	if schemas, ok := value.Value.([]string); ok {
		value.Value = sqlLiteral(schemas)
	}
	return nil
}

func (c *pgMetaConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	query = substitutePgMetaArgs(query, args)
	payload := struct {
		Query    string `json:"query"`
		ReadOnly bool   `json:"read_only"`
	}{Query: query, ReadOnly: true}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	body, err = c.access.DoRequest(ctx, "POST", "/postgres/query", strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("decode pg-meta rows: %w", err)
	}
	columns := orderedColumns(rows)
	values := make([][]driver.Value, len(rows))
	for index, row := range rows {
		values[index] = make([]driver.Value, len(columns))
		for columnIndex, column := range columns {
			values[index][columnIndex] = driverValue(row[column])
		}
	}
	return &pgMetaRows{columns: columns, values: values}, nil
}

func (c *pgMetaConn) Query(query string, args []driver.Value) (driver.Rows, error) {
	named := make([]driver.NamedValue, len(args))
	for index, arg := range args {
		named[index] = driver.NamedValue{Ordinal: index + 1, Value: arg}
	}
	return c.QueryContext(context.Background(), query, named)
}

func (r *pgMetaRows) Columns() []string { return r.columns }
func (r *pgMetaRows) Close() error      { return nil }

func (r *pgMetaRows) Next(dest []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(dest, r.values[r.index])
	r.index++
	return nil
}

func orderedColumns(rows []map[string]any) []string {
	seen := make(map[string]bool)
	var columns []string
	for _, row := range rows {
		for key := range row {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}
	return columns
}

func driverValue(value any) driver.Value {
	switch value := value.(type) {
	case nil, bool, string, []byte, int64, float64:
		return value
	default:
		body, err := json.Marshal(value)
		if err != nil {
			return fmt.Sprint(value)
		}
		return string(body)
	}
}

func substitutePgMetaArgs(query string, args []driver.NamedValue) string {
	for index := len(args); index > 0; index-- {
		placeholder := "$" + strconv.Itoa(index)
		query = strings.ReplaceAll(query, placeholder, sqlLiteral(args[index-1].Value))
	}
	return query
}

func sqlLiteral(value any) string {
	switch value := value.(type) {
	case nil:
		return "NULL"
	case string:
		if strings.HasPrefix(value, "'{") && strings.HasSuffix(value, "'::text[]") {
			return value
		}
		return "'" + strings.ReplaceAll(value, "'", "''") + "'"
	case []byte:
		text := string(value)
		if strings.HasPrefix(text, "'{") && strings.HasSuffix(text, "'::text[]") {
			return text
		}
		return "'" + strings.ReplaceAll(text, "'", "''") + "'"
	case []string:
		items := make([]string, len(value))
		for index, item := range value {
			items[index] = `"` + strings.ReplaceAll(item, `"`, `\"`) + `"`
		}
		return "'{" + strings.Join(items, ",") + "}'::text[]"
	case bool:
		return strconv.FormatBool(value)
	default:
		return fmt.Sprint(value)
	}
}
