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

package locks

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"regexp"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/sqlscan"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

//go:embed locks.sql
var LocksQuery string

type Result struct {
	Pid           int
	Relname       string
	Transactionid string
	Granted       bool
	Stmt          string
	Age           string
}

func Run(ctx context.Context, db *sql.DB, database string, fsys afero.Fs) error {
	rows, err := db.QueryContext(ctx, LocksQuery)
	if err != nil {
		return errors.Errorf("failed to query rows: %w", err)
	}
	result, err := sqlscan.CollectRows[Result](rows)
	if err != nil {
		return err
	}

	table := "|pid|relname|transaction id|granted|stmt|age|\n|-|-|-|-|-|-|\n"
	for _, r := range result {
		// remove whitespace from query
		re := regexp.MustCompile(`\s+|\r+|\n+|\t+|\v`)
		stmt := re.ReplaceAllString(r.Stmt, " ")

		// escape pipes in query
		re = regexp.MustCompile(`\|`)
		stmt = re.ReplaceAllString(stmt, `\|`)
		table += fmt.Sprintf("|`%d`|`%s`|`%s`|`%t`|%s|`%s`|\n", r.Pid, r.Relname, r.Transactionid, r.Granted, stmt, r.Age)
	}
	return utils.RenderTable(table)
}
