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

package resources

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
)

// buildDatabasesListSQL builds the read-only listing query. search, when set,
// is embedded via dollarQuote and matched with ILIKE; limit/offset are
// validated ints rendered directly. The total is selected separately from the
// page so an offset beyond the last row still reports it.
func buildDatabasesListSQL(search string, limit, offset int) string {
	var sql strings.Builder
	sql.WriteString("with filtered as (")
	sql.WriteString("select d.datname as database_name, ")
	sql.WriteString("pg_get_userbyid(d.datdba) as database_owner, ")
	sql.WriteString("coalesce(shobj_description(d.oid, 'pg_database'), '') as database_desc ")
	sql.WriteString("from pg_database d ")
	sql.WriteString("where not d.datistemplate and d.datallowconn")
	if strings.TrimSpace(search) != "" {
		sql.WriteString(" and d.datname ilike '%' || ")
		sql.WriteString(dollarQuote(search))
		sql.WriteString(" || '%'")
	}
	sql.WriteString("), page as (select * from filtered order by database_name limit ")
	sql.WriteString(itoa(limit))
	sql.WriteString(" offset ")
	sql.WriteString(itoa(offset))
	sql.WriteString(") ")
	sql.WriteString("select page.database_name, page.database_owner, page.database_desc, totals.total ")
	sql.WriteString("from (select count(*)::int as total from filtered) totals ")
	sql.WriteString("left join page on true order by page.database_name;")
	return sql.String()
}

type databaseRow struct {
	DatabaseName  *string `json:"database_name"`
	DatabaseOwner *string `json:"database_owner"`
	DatabaseDesc  *string `json:"database_desc"`
	Total         int     `json:"total"`
}

// parseDatabaseRows decodes the pg-meta body into byteplus.Database values and
// the post-filter total. Postgres system catalogs carry no create/update time,
// so those fields are left empty (a known difference from the old control-plane
// listing).
func parseDatabaseRows(body []byte, workspaceID, branchID string) ([]byteplus.Database, int, error) {
	var rows []databaseRow
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, 0, errors.Errorf("failed to parse databases list response: %w", err)
	}
	items := make([]byteplus.Database, 0, len(rows))
	total := 0
	for i, row := range rows {
		if i == 0 {
			total = row.Total
		}
		if row.DatabaseName == nil {
			continue
		}
		items = append(items, byteplus.Database{
			WorkspaceID:   workspaceID,
			BranchID:      branchID,
			DatabaseName:  *row.DatabaseName,
			DatabaseOwner: stringValue(row.DatabaseOwner),
			DatabaseDesc:  stringValue(row.DatabaseDesc),
		})
	}
	return items, total, nil
}

// ListDatabases lists the branch's databases over pg-meta.
func ListDatabases(ctx context.Context, client *byteplus.Client, workspaceID, branchID, search string, limit, offset int) ([]byteplus.Database, int, error) {
	body, err := ExecPgMetaSQL(ctx, client, workspaceID, branchID, buildDatabasesListSQL(search, limit, offset), true)
	if err != nil {
		return nil, 0, err
	}
	return parseDatabaseRows(body, workspaceID, branchID)
}

// CreateDatabase creates a database, optionally owned by owner, and records
// description as a COMMENT so ListDatabases can read it back.
func CreateDatabase(ctx context.Context, client *byteplus.Client, workspaceID, branchID, name, owner, description string) error {
	if strings.TrimSpace(owner) != "" {
		if err := execComposed(ctx, client, workspaceID, branchID, "create database %I owner %I", name, owner); err != nil {
			return err
		}
	} else if err := execComposed(ctx, client, workspaceID, branchID, "create database %I", name); err != nil {
		return err
	}
	if strings.TrimSpace(description) != "" {
		if err := execComposed(ctx, client, workspaceID, branchID, "comment on database %I is %L", name, description); err != nil {
			return err
		}
	}
	return nil
}

// DropDatabase drops the named database.
func DropDatabase(ctx context.Context, client *byteplus.Client, workspaceID, branchID, name string) error {
	return execComposed(ctx, client, workspaceID, branchID, "drop database %I", name)
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
