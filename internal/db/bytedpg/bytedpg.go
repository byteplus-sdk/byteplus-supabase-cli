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

// Package bytedpg is the compatibility boundary for managed PostgreSQL
// connections. Connections use the public PostgreSQL URL returned by
// BytePlus and the standard pgx/v5 driver.
package bytedpg

import (
	"context"
	"database/sql"
	"database/sql/driver"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/jackc/pgconn"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

type options struct {
	mutators []func(*pgx.ConnConfig)
}

type Option func(*options)

func WithConnConfig(mutator func(*pgx.ConnConfig)) Option {
	return func(o *options) {
		o.mutators = append(o.mutators, mutator)
	}
}

func Open(ctx context.Context, config pgconn.Config, opts ...Option) (*sql.DB, error) {
	connector, err := NewConnector(config, opts...)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		utils.SetConnectSuggestion(err)
		return nil, errors.Errorf("failed to connect to public PostgreSQL: %w", err)
	}
	return db, nil
}

func NewConnector(config pgconn.Config, opts ...Option) (driver.Connector, error) {
	parsed, err := pgx.ParseConfig(utils.ToPostgresURL(config))
	if err != nil {
		return nil, errors.Errorf("failed to parse database connection string: %w", err)
	}
	options := options{}
	for _, apply := range opts {
		apply(&options)
	}
	for _, mutate := range options.mutators {
		mutate(parsed)
	}
	return stdlib.GetConnector(*parsed), nil
}
