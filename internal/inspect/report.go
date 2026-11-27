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

package inspect

import (
	"context"
	"database/sql"
	"embed"
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/reset"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/pgss"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	_ "github.com/mithrandie/csvq-driver"
	"github.com/spf13/afero"
)

//go:embed **/*.sql
var queries embed.FS

func Report(ctx context.Context, outDir string, db *sql.DB, database string, fsys afero.Fs) error {
	outDir = filepath.Join(outDir, time.Now().Format("2006-01-02"))
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(utils.CurrentDirAbs, outDir)
	}
	if err := utils.MkdirIfNotExistFS(fsys, outDir); err != nil {
		return err
	}
	// Every report is streamed with COPY ... TO STDOUT, which database/sql does
	// not model. Pin a single connection so each query can reach the pgx
	// connection underneath it.
	conn, err := db.Conn(ctx)
	if err != nil {
		return errors.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Close()
	// Resolve the pg_stat_statements schema once for the whole sweep, on the
	// same pinned connection the queries run on. A lookup that fails for the
	// extension being disabled is carried into Prepare, which degrades or skips
	// the queries that read it; any other failure is fatal.
	ssSchema, ssErr := pgss.ResolveSchema(ctx, conn)
	if ssErr != nil && !errors.Is(ssErr, pgss.ErrNotEnabled) {
		return ssErr
	}
	fmt.Fprintln(os.Stderr, "Running queries...")
	if err := fs.WalkDir(queries, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return errors.Errorf("failed to walk queries: %w", err)
		}
		if d.IsDir() {
			return nil
		}
		query, err := queries.ReadFile(path)
		if err != nil {
			return errors.Errorf("failed to read query: %w", err)
		}
		name := strings.Split(d.Name(), ".")[0]
		prepared, ok := pgss.Prepare(string(query), ssSchema, ssErr)
		if !ok {
			fmt.Fprintf(os.Stderr, "Skipping %s: %s\n", name, pgss.ErrNotEnabled)
			return nil
		}
		outPath := filepath.Join(outDir, fmt.Sprintf("%s.csv", name))
		return copyToCSV(ctx, prepared, database, outPath, conn, fsys)
	}); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Reports saved to "+utils.Bold(outDir))
	return printSummary(ctx, outDir)
}

var ignoreSchemas = fmt.Sprintf("'{%s}'::text[]", strings.Join(reset.LikeEscapeSchema(utils.InternalSchemas), ","))

func copyToCSV(ctx context.Context, query, database, outPath string, conn *sql.Conn, fsys afero.Fs) error {
	return writeRowsToCSV(ctx, query, database, outPath, conn, fsys)
}

func writeRowsToCSV(ctx context.Context, query, database, outPath string, conn *sql.Conn, fsys afero.Fs) error {
	rows, err := conn.QueryContext(ctx, query, ignoreSchemas, database)
	if err != nil {
		return errors.Errorf("failed to query report rows: %w", err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return errors.Errorf("failed to read report columns: %w", err)
	}
	file, err := fsys.OpenFile(outPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return errors.Errorf("failed to create report output: %w", err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write(columns); err != nil {
		return err
	}
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for rows.Next() {
		for index := range values {
			dest[index] = &values[index]
		}
		if err := rows.Scan(dest...); err != nil {
			return errors.Errorf("failed to scan report row: %w", err)
		}
		record := make([]string, len(values))
		for index, value := range values {
			record[index] = fmt.Sprint(value)
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return errors.Errorf("failed to read report rows: %w", err)
	}
	writer.Flush()
	return writer.Error()
}

func wrapQuery(query string, args ...string) string {
	for i, v := range args {
		query = strings.ReplaceAll(query, fmt.Sprintf("$%d", i+1), v)
	}
	return fmt.Sprintf("COPY (%s) TO STDOUT WITH CSV HEADER", query)
}

//go:embed templates/rules.toml
var rulesConfig embed.FS

func printSummary(ctx context.Context, outDir string) error {
	if len(utils.Config.Experimental.Inspect.Rules) == 0 {
		fmt.Fprintln(os.Stderr, "Loading default rules...")
		if _, err := toml.DecodeFS(rulesConfig, "templates/rules.toml", &utils.Config.Experimental.Inspect); err != nil {
			return errors.Errorf("failed load default rules: %w", err)
		}
	}
	// Open csvq database rooted at the output directory
	db, err := sql.Open("csvq", outDir)
	if err != nil {
		return err
	}
	defer db.Close()
	// Build report summary table
	table := "RULE|STATUS|MATCHES\n|-|-|-|\n"
	filePattern := regexp.MustCompile("`([^`]+\\.csv)`")
	for _, r := range utils.Config.Experimental.Inspect.Rules {
		if matches := filePattern.FindStringSubmatch(r.Query); len(matches) == 2 {
			info, err := os.Stat(filepath.Join(outDir, matches[1]))
			if err == nil && info.Size() <= 1 {
				table += fmt.Sprintf("|`%s`|`%s`|`-`|\n", r.Name, r.Pass)
				continue
			}
		}
		row := db.QueryRowContext(ctx, r.Query)
		// find matching rule
		var status string
		var match sql.NullString
		if err := row.Scan(&match); errors.Is(err, sql.ErrNoRows) {
			status = r.Pass
		} else if err != nil {
			status = err.Error()
		} else if !match.Valid || match.String == "" {
			status = r.Pass
		} else {
			status = r.Fail
		}
		if !match.Valid {
			match.String = "-"
		}
		table += fmt.Sprintf("|`%s`|`%s`|`%s`|\n", r.Name, status, match.String)
	}
	return utils.RenderTable(table)
}
