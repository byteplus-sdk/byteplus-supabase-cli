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

package bytedpg

import (
	"testing"

	"github.com/jackc/pgconn"
	pgx "github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var dbConfig = pgconn.Config{
	Host:     "db.example.com",
	Port:     5432,
	User:     "postgres",
	Password: "password",
	Database: "postgres",
}

func TestNewConnectorUsesPublicPostgresConfig(t *testing.T) {
	connector, err := NewConnector(dbConfig)
	require.NoError(t, err)
	assert.NotNil(t, connector)
}

func TestNewConnectorAppliesConfigMutator(t *testing.T) {
	connector, err := NewConnector(dbConfig, WithConnConfig(func(config *pgx.ConnConfig) {
		config.RuntimeParams["application_name"] = "byteplus-supabase-cli"
	}))
	require.NoError(t, err)
	assert.NotNil(t, connector)
}
