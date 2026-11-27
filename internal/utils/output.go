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

package utils

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"
	"github.com/go-errors/errors"
	"github.com/go-viper/mapstructure/v2"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

const (
	OutputEnv    = "env"
	OutputCsv    = "csv"
	OutputJson   = "json"
	OutputPretty = "pretty"
	OutputToml   = "toml"
	OutputTsv    = "tsv"
	OutputYaml   = "yaml"

	// OutputMetadata is used with certain SSO commands only.
	OutputMetadata = "metadata"
)

var OutputFormat = EnumFlag{
	Allowed: []string{
		OutputEnv,
		OutputCsv,
		OutputPretty,
		OutputJson,
		OutputToml,
		OutputTsv,
		OutputYaml,
	},
	Value: OutputPretty,
}

const OutputFormatDescription = "command output format: pretty, json, yaml, toml, csv, tsv, or env where supported (env is only for flat KEY=VALUE output)"

var ErrEnvNotSupported = errors.New("--output env flag is not supported")

func EncodeOutput(format string, w io.Writer, value any) error {
	switch format {
	case OutputCsv, OutputTsv:
		if err := encodeDelimited(w, value, format == OutputTsv); err != nil {
			return err
		}

	case OutputEnv:
		mapvalue, err := ToEnvMap(value)
		if err != nil {
			return err
		}

		out, err := godotenv.Marshal(mapvalue)
		if err != nil {
			return errors.Errorf("failed to marshal env map: %w", err)
		}

		if _, err := fmt.Fprintln(w, out); err != nil {
			return errors.Errorf("failed to write encoded output: %w", err)
		}

	case OutputJson:
		enc := json.NewEncoder(w)
		// Preserve <, >, and & verbatim. The default encoder escapes them to
		// \u003c, \u003e, and \u0026 for safe embedding in HTML, which corrupts
		// URLs, SQL, and shell snippets in CLI output that is never rendered as
		// HTML.
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")

		if err := enc.Encode(value); err != nil {
			return errors.Errorf("failed to output json: %w", err)
		}

	case OutputYaml:
		enc := yaml.NewEncoder(w)
		if err := enc.Encode(value); err != nil {
			return errors.Errorf("failed to output yaml: %w", err)
		}

	case OutputToml:
		enc := toml.NewEncoder(w)
		if err := enc.Encode(value); err != nil {
			return errors.Errorf("failed to output toml: %w", err)
		}

	default:
		return errors.Errorf("Unsupported output encoding %q", format)
	}
	return nil
}

func encodeDelimited(w io.Writer, value any, tsv bool) error {
	body, err := json.Marshal(value)
	if err != nil {
		return errors.Errorf("failed to prepare delimited output: %w", err)
	}
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return errors.Errorf("failed to decode delimited output: %w", err)
	}
	rows := delimitedRows(decoded)
	if len(rows) == 0 {
		return nil
	}
	columns := make([]string, 0)
	seen := map[string]bool{}
	for _, row := range rows {
		for key := range row {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}
	sort.Strings(columns)
	writer := csv.NewWriter(w)
	if tsv {
		writer.Comma = '\t'
	}
	if err := writer.Write(columns); err != nil {
		return errors.Errorf("failed to write delimited header: %w", err)
	}
	for _, row := range rows {
		record := make([]string, len(columns))
		for index, column := range columns {
			record[index] = fmt.Sprint(row[column])
		}
		if err := writer.Write(record); err != nil {
			return errors.Errorf("failed to write delimited row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return errors.Errorf("failed to flush delimited output: %w", err)
	}
	return nil
}

func delimitedRows(value any) []map[string]any {
	switch typed := value.(type) {
	case []any:
		rows := make([]map[string]any, 0, len(typed))
		for _, item := range typed {
			rows = append(rows, flattenDelimitedRow(item))
		}
		return rows
	case map[string]any:
		if items, ok := typed["items"].([]any); ok {
			rows := make([]map[string]any, 0, len(items))
			for _, item := range items {
				rows = append(rows, flattenDelimitedRow(item))
			}
			return rows
		}
		return []map[string]any{flattenDelimitedRow(typed)}
	default:
		return []map[string]any{{"value": typed}}
	}
}

func flattenDelimitedRow(value any) map[string]any {
	row := map[string]any{}
	flattenDelimitedValue(row, "", value)
	return row
}

func flattenDelimitedValue(row map[string]any, prefix string, value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, nested := range typed {
			name := key
			if prefix != "" {
				name = prefix + "." + key
			}
			flattenDelimitedValue(row, name, nested)
		}
	case []any:
		body, _ := json.Marshal(typed)
		row[prefix] = string(body)
	default:
		row[prefix] = typed
	}
}

func ToEnvMap(value any) (map[string]string, error) {
	var result map[string]any
	if dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		TagName: "json",
		Result:  &result,
	}); err != nil {
		return nil, errors.Errorf("failed to init decoder: %w", err)
	} else if err := dec.Decode(value); err != nil {
		return nil, errors.Errorf("failed to decode env: %w", err)
	}
	v := viper.New()
	if err := v.MergeConfigMap(result); err != nil {
		return nil, errors.Errorf("failed to merge env: %w", err)
	}
	keys := v.AllKeys()
	mapvalue := make(map[string]string, len(keys))
	for _, k := range keys {
		name := strings.ToUpper(strings.ReplaceAll(k, ".", "_"))
		mapvalue[name] = v.GetString(k)
	}
	return mapvalue, nil
}

func RenderTable(markdown string) error {
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(styles.AsciiStyle),
		glamour.WithWordWrap(-1),
	)
	if err != nil {
		return errors.Errorf("failed to initialise terminal renderer: %w", err)
	}
	out, err := r.Render(markdown)
	if err != nil {
		return errors.Errorf("failed to render markdown: %w", err)
	}
	fmt.Print(out)
	return nil
}

func FormatTableValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	value = strings.ReplaceAll(value, "|", "\\|")
	return strings.ReplaceAll(value, "`", "\\`")
}
