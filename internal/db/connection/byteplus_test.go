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

package connection

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractPostgresURL(t *testing.T) {
	t.Run("returns raw url", func(t *testing.T) {
		assert.Equal(t,
			"postgresql://postgres:secret@db.example.com/postgres?sslmode=require",
			extractPostgresURL("postgresql://postgres:secret@db.example.com/postgres?sslmode=require"),
		)
	})

	t.Run("extracts psql command url", func(t *testing.T) {
		assert.Equal(t,
			"postgresql://postgres:secret@db.example.com/postgres?sslmode=require",
			extractPostgresURL("psql 'postgresql://postgres:secret@db.example.com/postgres?sslmode=require'"),
		)
	})
}

func TestMaskConnectionString(t *testing.T) {
	t.Run("masks password in postgres url", func(t *testing.T) {
		got := MaskConnectionString("postgresql://postgres:secret@db.example.com/postgres?sslmode=require", false)
		assert.Equal(t, "postgresql://postgres:****@db.example.com/postgres?sslmode=require", got)
	})

	t.Run("masks password in psql command", func(t *testing.T) {
		got := MaskConnectionString("psql 'postgres://postgres:secret@db.example.com/postgres'", false)
		assert.Equal(t, "psql 'postgres://postgres:****@db.example.com/postgres'", got)
	})

	t.Run("reveals when requested", func(t *testing.T) {
		raw := "postgresql://postgres:secret@db.example.com/postgres"
		assert.Equal(t, raw, MaskConnectionString(raw, true))
	})

	t.Run("leaves values without password unchanged", func(t *testing.T) {
		raw := "postgresql://postgres@db.example.com/postgres"
		assert.Equal(t, raw, MaskConnectionString(raw, false))
	})
}
