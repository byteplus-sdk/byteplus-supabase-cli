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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDollarQuoteChoosesUnusedTag(t *testing.T) {
	assert.Equal(t, "$q$value'$q$", dollarQuote("value'"))
	assert.Equal(t, "$q0$value$q$tail$q0$", dollarQuote("value$q$tail"))
}

func TestBuildAccountsListSQLUsesDataPlaneSafePagination(t *testing.T) {
	sql := buildAccountsListSQL("owner$q%'_", 10, 20)

	assert.Contains(t, sql, "from pg_roles r")
	assert.Contains(t, sql, "r.rolname !~ '^pg_'")
	assert.Contains(t, sql, "$q$owner$q%'_$q$")
	assert.Contains(t, sql, "limit 10 offset 20")
	assert.Contains(t, sql, "select count(*)::int as total from filtered")
	assert.Contains(t, sql, "left join page on true")
}

func TestBuildDatabasesListSQLUsesDataPlaneSafePagination(t *testing.T) {
	sql := buildDatabasesListSQL("app'db", 100, 0)

	assert.Contains(t, sql, "from pg_database d")
	assert.Contains(t, sql, "$q$app'db$q$")
	assert.Contains(t, sql, "limit 100 offset 0")
	assert.Contains(t, sql, "select count(*)::int as total from filtered")
	assert.Contains(t, sql, "left join page on true")
}

func TestParseAccountRowsKeepsTotalForEmptyPage(t *testing.T) {
	items, total, err := parseAccountRows(
		[]byte(`[{"account_name":null,"account_desc":null,"total":12}]`),
		"ws-1",
		"branch-1",
	)

	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Equal(t, 12, total)
}

func TestParseDatabaseRowsMapsDataPlaneResponse(t *testing.T) {
	items, total, err := parseDatabaseRows(
		[]byte(`[
			{"database_name":"app","database_owner":"owner","database_desc":"primary","total":2},
			{"database_name":"audit","database_owner":"postgres","database_desc":"","total":2}
		]`),
		"ws-1",
		"branch-1",
	)

	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, 2, total)
	assert.Equal(t, "ws-1", items[0].WorkspaceID)
	assert.Equal(t, "branch-1", items[0].BranchID)
	assert.Equal(t, "app", items[0].DatabaseName)
	assert.Equal(t, "owner", items[0].DatabaseOwner)
	assert.Equal(t, "primary", items[0].DatabaseDesc)
}

func TestParseListRowsRejectsInvalidDataPlaneResponse(t *testing.T) {
	_, _, accountErr := parseAccountRows([]byte(`{"error":"unexpected"}`), "ws-1", "branch-1")
	_, _, databaseErr := parseDatabaseRows([]byte(`not-json`), "ws-1", "branch-1")

	assert.ErrorContains(t, accountErr, "failed to parse accounts list response")
	assert.ErrorContains(t, databaseErr, "failed to parse databases list response")
}

func TestExecutePgMetaSQLUsesSupabaseHTTP(t *testing.T) {
	var request pgMetaQuery
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/postgres/query", r.URL.Path)
		assert.Equal(t, "service-role-key", r.Header.Get("apikey"))
		assert.Equal(t, "Bearer service-role-key", r.Header.Get("Authorization"))
		assert.Equal(t, byteplus.RequestSourceCLI, r.Header.Get(byteplus.HeaderFrom))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		_, _ = w.Write([]byte(`[{"ok":true}]`))
	}))
	defer server.Close()

	body, err := executePgMetaSQL(context.Background(), byteplus.PgMetaAccess{
		BaseURL:        server.URL,
		ServiceRoleKey: "service-role-key",
	}, "select 1", true)

	require.NoError(t, err)
	assert.JSONEq(t, `[{"ok":true}]`, string(body))
	assert.Equal(t, pgMetaQuery{Query: "select 1", ReadOnly: true}, request)
}

func TestExecutePgMetaSQLPassesThroughGatewayError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Tt-Logid", "log-id-1")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"role already exists"}`))
	}))
	defer server.Close()

	_, err := executePgMetaSQL(context.Background(), byteplus.PgMetaAccess{
		BaseURL:        server.URL,
		ServiceRoleKey: "service-role-key",
	}, "create role existing", false)

	var statusErr *byteplus.StatusError
	require.ErrorAs(t, err, &statusErr)
	assert.Equal(t, http.StatusBadRequest, statusErr.StatusCode)
	assert.JSONEq(t, `{"error":"role already exists"}`, statusErr.Body)
	assert.Equal(t, "log-id-1", statusErr.RequestID)
}
