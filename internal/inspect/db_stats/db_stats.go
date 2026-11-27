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

package db_stats

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/reset"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/pgss"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/sqlscan"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

//go:embed db_stats.sql
var DBStatsQuery string

type Result struct {
	Database_size          string
	Total_index_size       string
	Total_table_size       string
	Total_toast_size       string
	Time_since_stats_reset string
	Index_hit_rate         string
	Table_hit_rate         string
	WAL_size               string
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
	// db-stats only reads pg_stat_statements for one field, so it degrades to a
	// query that runs without the extension rather than failing when it is
	// absent. Prepare returns ok=false only when the schema lookup itself
	// failed for a reason other than the extension being disabled.
	schema, resolveErr := pgss.ResolveSchema(ctx, conn)
	query, ok := pgss.Prepare(DBStatsQuery, schema, resolveErr)
	if !ok {
		return resolveErr
	}
	rows, err := conn.QueryContext(ctx, query, reset.LikeEscapeSchema(utils.InternalSchemas), database)
	if err != nil {
		return errors.Errorf("failed to query rows: %w", err)
	}
	result, err := sqlscan.CollectRows[Result](rows)
	if err != nil {
		return err
	}

	table := "|Name|Database Size|Total Index Size|Total Table Size|Total Toast Size|Time Since Stats Reset|Index Hit Rate|Table Hit Rate|WAL Size|\n|-|-|-|-|-|-|-|-|-|\n"
	for _, r := range result {
		table += fmt.Sprintf("|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n", database, r.Database_size, r.Total_index_size, r.Total_table_size, r.Total_toast_size, r.Time_since_stats_reset, r.Index_hit_rate, r.Table_hit_rate, r.WAL_size)
	}
	return utils.RenderTable(table)
}
