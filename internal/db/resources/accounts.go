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

// buildAccountsListSQL builds the read-only listing query for database accounts
// (Postgres roles). Internal pg_* roles are excluded. search, when set, is
// embedded via dollarQuote and matched with ILIKE. The total is selected
// separately from the page so an offset beyond the last row still reports it.
func buildAccountsListSQL(search string, limit, offset int) string {
	var sql strings.Builder
	sql.WriteString("with filtered as (")
	sql.WriteString("select r.rolname as account_name, ")
	sql.WriteString("coalesce(shobj_description(r.oid, 'pg_authid'), '') as account_desc ")
	sql.WriteString("from pg_roles r ")
	sql.WriteString("where r.rolname !~ '^pg_'")
	if strings.TrimSpace(search) != "" {
		sql.WriteString(" and r.rolname ilike '%' || ")
		sql.WriteString(dollarQuote(search))
		sql.WriteString(" || '%'")
	}
	sql.WriteString("), page as (select * from filtered order by account_name limit ")
	sql.WriteString(itoa(limit))
	sql.WriteString(" offset ")
	sql.WriteString(itoa(offset))
	sql.WriteString(") ")
	sql.WriteString("select page.account_name, page.account_desc, totals.total ")
	sql.WriteString("from (select count(*)::int as total from filtered) totals ")
	sql.WriteString("left join page on true order by page.account_name;")
	return sql.String()
}

type accountRow struct {
	AccountName *string `json:"account_name"`
	AccountDesc *string `json:"account_desc"`
	Total       int     `json:"total"`
}

// parseAccountRows decodes the pg-meta body into byteplus.DBAccount values and
// the post-filter total. Create/update time have no pg_roles equivalent and are
// left empty (a known difference from the old control-plane listing).
func parseAccountRows(body []byte, workspaceID, branchID string) ([]byteplus.DBAccount, int, error) {
	var rows []accountRow
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, 0, errors.Errorf("failed to parse accounts list response: %w", err)
	}
	items := make([]byteplus.DBAccount, 0, len(rows))
	total := 0
	for i, row := range rows {
		if i == 0 {
			total = row.Total
		}
		if row.AccountName == nil {
			continue
		}
		items = append(items, byteplus.DBAccount{
			WorkspaceID: workspaceID,
			BranchID:    branchID,
			AccountName: *row.AccountName,
			AccountDesc: stringValue(row.AccountDesc),
		})
	}
	return items, total, nil
}

// ListAccounts lists the branch's database accounts over pg-meta.
func ListAccounts(ctx context.Context, client *byteplus.Client, workspaceID, branchID, search string, limit, offset int) ([]byteplus.DBAccount, int, error) {
	body, err := ExecPgMetaSQL(ctx, client, workspaceID, branchID, buildAccountsListSQL(search, limit, offset), true)
	if err != nil {
		return nil, 0, err
	}
	return parseAccountRows(body, workspaceID, branchID)
}

// CreateAccount creates a login role with the given password and records
// description as a COMMENT so ListAccounts can read it back.
func CreateAccount(ctx context.Context, client *byteplus.Client, workspaceID, branchID, name, password, description string) error {
	if err := execComposed(ctx, client, workspaceID, branchID, "create role %I login password %L", name, password); err != nil {
		return err
	}
	if strings.TrimSpace(description) != "" {
		if err := execComposed(ctx, client, workspaceID, branchID, "comment on role %I is %L", name, description); err != nil {
			return err
		}
	}
	return nil
}

// DeleteAccount drops the named role.
func DeleteAccount(ctx context.Context, client *byteplus.Client, workspaceID, branchID, name string) error {
	return execComposed(ctx, client, workspaceID, branchID, "drop role %I", name)
}

// ResetAccountPassword sets a new password on the named role.
func ResetAccountPassword(ctx context.Context, client *byteplus.Client, workspaceID, branchID, name, password string) error {
	return execComposed(ctx, client, workspaceID, branchID, "alter role %I with password %L", name, password)
}
