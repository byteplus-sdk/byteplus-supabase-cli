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

// Package sqlscan is the database/sql counterpart of pkg/pgxv5's row
// collection helpers. The inspect commands connect through the bytedpg
// database/sql driver, which yields *sql.Rows rather than pgx.Rows, but the
// result structs and their `db` tags are unchanged — so the mapping rules here
// deliberately mirror pgxv5.ScanRowToStruct: match by column name (case
// insensitive), honour the `db` tag, skip `db:"-"` fields, and flatten
// anonymous embedded structs.
package sqlscan

import (
	"database/sql"
	"reflect"
	"strings"

	"github.com/go-errors/errors"
)

// CollectStrings scans a single-column result set into a slice of strings.
func CollectStrings(rows *sql.Rows) ([]string, error) {
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, errors.Errorf("failed to scan rows: %w", err)
		}
		result = append(result, value)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.Errorf("failed to parse rows: %w", err)
	}
	return result, nil
}

// CollectRows iterates through rows, scanning each one into a T and collecting
// the results into a slice.
func CollectRows[T any](rows *sql.Rows) ([]T, error) {
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, errors.Errorf("failed to read columns: %w", err)
	}

	slice := []T{}

	for rows.Next() {
		var value T
		if err := scanRowToStruct(rows, &value, columns); err != nil {
			return nil, err
		}
		slice = append(slice, value)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Errorf("failed to collect rows: %w", err)
	}

	return slice, nil
}

// ScanRowToStruct scans the current row into the struct pointed to by dst.
func ScanRowToStruct(rows *sql.Rows, dst any) error {
	columns, err := rows.Columns()
	if err != nil {
		return errors.Errorf("failed to read columns: %w", err)
	}
	return scanRowToStruct(rows, dst, columns)
}

// scanRowToStruct takes the column names as an argument so that CollectRows
// resolves them once per result set instead of once per row.
func scanRowToStruct(rows *sql.Rows, dst any, columns []string) error {
	dstValue := reflect.ValueOf(dst)
	if dstValue.Kind() != reflect.Ptr {
		return errors.Errorf("dst not a pointer")
	}

	scanTargets, err := appendScanTargets(dstValue.Elem(), nil, columns)
	if err != nil {
		return err
	}

	for i, t := range scanTargets {
		if t == nil {
			return errors.Errorf("struct doesn't have corresponding row field %s", columns[i])
		}
	}

	if err := rows.Scan(scanTargets...); err != nil {
		return errors.Errorf("failed to scan targets: %w", err)
	}
	return nil
}

const structTagKey = "db"

func fieldPosByName(columns []string, field string) int {
	for i, name := range columns {
		if strings.EqualFold(name, field) {
			return i
		}
	}
	return -1
}

func appendScanTargets(dstElemValue reflect.Value, scanTargets []any, columns []string) ([]any, error) {
	var err error
	dstElemType := dstElemValue.Type()

	if scanTargets == nil {
		scanTargets = make([]any, len(columns))
	}

	for i := 0; i < dstElemType.NumField(); i++ {
		sf := dstElemType.Field(i)
		if sf.PkgPath != "" && !sf.Anonymous {
			// Field is unexported, skip it.
			continue
		}
		// Handle anonymous struct embedding, but do not try to handle embedded pointers.
		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			scanTargets, err = appendScanTargets(dstElemValue.Field(i), scanTargets, columns)
			if err != nil {
				return nil, err
			}
		} else {
			colName := GetColumnName(sf)
			if len(colName) == 0 {
				// Field is ignored, skip it.
				continue
			}
			fpos := fieldPosByName(columns, colName)
			if fpos == -1 || fpos >= len(scanTargets) {
				return nil, errors.Errorf("cannot find field %s in returned row", colName)
			}
			scanTargets[fpos] = dstElemValue.Field(i).Addr().Interface()
		}
	}

	return scanTargets, err
}

// GetColumnName resolves the column a struct field maps to: the `db` tag when
// present, the field name otherwise, and "" when the field is tagged `db:"-"`.
func GetColumnName(sf reflect.StructField) string {
	dbTag, dbTagPresent := sf.Tag.Lookup(structTagKey)
	if !dbTagPresent {
		return sf.Name
	}
	if dbTag = strings.Split(dbTag, ",")[0]; dbTag != "-" {
		return dbTag
	}
	return ""
}
