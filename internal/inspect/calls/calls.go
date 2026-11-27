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

package calls

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"regexp"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/pgss"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/sqlscan"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

//go:embed calls.sql
var CallsQuery string

type Result struct {
	Total_exec_time string
	Prop_exec_time  string
	Ncalls          string
	Sync_io_time    string
	Query           string
}

func Run(ctx context.Context, db *sql.DB, database string, fsys afero.Fs) error {
	// Pin one connection so the schema is resolved on the same node the query
	// runs on, and so the two round trips do not bounce between pooled
	// connections.
	conn, err := db.Conn(ctx)
	if err != nil {
		return errors.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Close()
	schema, err := pgss.ResolveSchema(ctx, conn)
	if err != nil {
		return err
	}
	rows, err := conn.QueryContext(ctx, pgss.Qualify(CallsQuery, schema))
	if err != nil {
		return errors.Errorf("failed to query rows: %w", err)
	}
	result, err := sqlscan.CollectRows[Result](rows)
	if err != nil {
		return err
	}
	// TODO: implement a markdown table marshaller
	table := "|Query|Total Execution Time|Proportion of total exec time|Number Calls|Sync IO time|\n|-|-|-|-|-|\n"
	for _, r := range result {
		// remove whitespace from query
		re := regexp.MustCompile(`\s+|\r+|\n+|\t+|\v`)
		query := re.ReplaceAllString(r.Query, " ")

		// escape pipes in query
		re = regexp.MustCompile(`\|`)
		query = re.ReplaceAllString(query, `\|`)
		table += fmt.Sprintf("|`%s`|`%s`|`%s`|`%s`|`%s`|\n", query, r.Total_exec_time, r.Prop_exec_time, r.Ncalls, r.Sync_io_time)
	}
	return utils.RenderTable(table)
}
