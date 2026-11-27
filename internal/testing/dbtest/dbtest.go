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

// Package dbtest connects a pgtest mock server to a database/sql handle opened
// through the bytedpg driver, which is how the inspect commands reach Postgres.
//
// pgtest.MockConn.Intercept configures a pgx/v4 client. bytedpg is built on
// pgx/v5, so the equivalent wiring lives here rather than in pkg/pgtest, which
// would otherwise have to depend on both pgx versions and on the driver.
package dbtest

import (
	"context"
	"database/sql"
	"net"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/bytedpg"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/pgtest"
	"github.com/jackc/pgconn"
	pgx "github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// MockDB returns a *sql.DB whose connections are served by mock. The caller
// must close it before closing the mock, so that the mock sees the client
// terminate:
//
//	conn := pgtest.NewConn()
//	defer conn.Close(t)
//	db := dbtest.MockDB(t, conn, dbConfig)
//	defer db.Close()
func MockDB(t *testing.T, mock *pgtest.MockConn, config pgconn.Config) *sql.DB {
	t.Helper()
	mock.ExpectStartup(config.User, config.Database)
	connector, err := bytedpg.NewConnector(config,
		bytedpg.WithConnConfig(func(cc *pgx.ConnConfig) {
			cc.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return mock.Dial(ctx)
			}
			cc.LookupFunc = func(ctx context.Context, host string) ([]string, error) {
				return []string{"127.0.0.1"}, nil
			}
			cc.TLSConfig = nil
		}),
	)
	require.NoError(t, err)
	return sql.OpenDB(connector)
}
