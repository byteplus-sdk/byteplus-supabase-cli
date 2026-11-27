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
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeOutput(t *testing.T) {
	t.Run("encodes flat env", func(t *testing.T) {
		input := map[string]string{
			"DATABASE_URL": "postgres://user:pass@host:5432/db",
			"API_KEY":      "secret-key",
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputEnv, &buf, input)
		assert.NoError(t, err)
		expected := "API_KEY=\"secret-key\"\nDATABASE_URL=\"postgres://user:pass@host:5432/db\"\n"
		assert.Equal(t, expected, buf.String())
	})

	t.Run("encodes nested env", func(t *testing.T) {
		input := map[string]any{
			"FOO": map[string]any{
				"BAR": 123,
			},
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputEnv, &buf, input)
		assert.NoError(t, err)
		assert.Equal(t, "FOO_BAR=123\n", buf.String())
	})

	t.Run("encodes json format", func(t *testing.T) {
		input := map[string]any{
			"name": "test",
			"config": map[string]any{
				"port":    5432,
				"enabled": true,
			},
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputJson, &buf, input)
		assert.NoError(t, err)
		expected := `{
  "config": {
    "enabled": true,
    "port": 5432
  },
  "name": "test"
}
`
		assert.Equal(t, expected, buf.String())
	})

	t.Run("encodes yaml format", func(t *testing.T) {
		input := map[string]any{
			"name": "test",
			"config": map[string]any{
				"port":    5432,
				"enabled": true,
			},
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputYaml, &buf, input)
		assert.NoError(t, err)
		expected := `config:
    enabled: true
    port: 5432
name: test
`
		assert.Equal(t, expected, buf.String())
	})

	t.Run("encodes toml format", func(t *testing.T) {
		input := map[string]any{
			"name": "test",
			"config": map[string]any{
				"port":    5432,
				"enabled": true,
			},
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputToml, &buf, input)
		assert.NoError(t, err)
		expected := `name = "test"

[config]
  enabled = true
  port = 5432
`
		assert.Equal(t, expected, buf.String())
	})

	t.Run("encodes list envelope as csv without pagination prose", func(t *testing.T) {
		input := map[string]any{
			"items": []map[string]any{
				{"id": "a", "name": "alpha"},
				{"id": "b", "name": "beta"},
			},
			"count": 2,
			"total": 5,
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputCsv, &buf, input)
		require.NoError(t, err)
		assert.Equal(t, "id,name\na,alpha\nb,beta\n", buf.String())
		assert.NotContains(t, buf.String(), "Showing")
	})

	t.Run("encodes list envelope as tsv without pagination prose", func(t *testing.T) {
		input := map[string]any{
			"items": []map[string]any{{"id": "a", "name": "alpha"}},
			"count": 1,
			"total": 5,
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputTsv, &buf, input)
		require.NoError(t, err)
		assert.Equal(t, "id\tname\na\talpha\n", buf.String())
		assert.NotContains(t, buf.String(), "Showing")
	})

	t.Run("does not HTML-escape special characters in json", func(t *testing.T) {
		input := map[string]any{
			"query":      "select * from t where a < b and c > d",
			"connection": "postgres://user:pass@host/db?a=1&b=2",
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputJson, &buf, input)
		require.NoError(t, err)
		out := buf.String()
		assert.Contains(t, out, "a < b and c > d")
		assert.Contains(t, out, "a=1&b=2")
		assert.NotContains(t, out, `\u003c`)
		assert.NotContains(t, out, `\u003e`)
		assert.NotContains(t, out, `\u0026`)
	})

	t.Run("fails with unsupported format", func(t *testing.T) {
		var buf bytes.Buffer
		err := EncodeOutput("invalid", &buf, nil)
		assert.ErrorContains(t, err, `Unsupported output encoding "invalid"`)
	})

	t.Run("handles complex nested structures", func(t *testing.T) {
		input := map[string]any{
			"database": map[string]any{
				"connections": []map[string]any{
					{
						"host": "localhost",
						"port": 5432,
					},
					{
						"host": "remote",
						"port": 6543,
					},
				},
				"settings": map[string]any{
					"max_connections": 100,
					"ssl_enabled":     true,
				},
			},
		}
		var buf bytes.Buffer
		err := EncodeOutput(OutputJson, &buf, input)
		require.NoError(t, err)
		expected := `{
  "database": {
    "connections": [
      {
        "host": "localhost",
        "port": 5432
      },
      {
        "host": "remote",
        "port": 6543
      }
    ],
    "settings": {
      "max_connections": 100,
      "ssl_enabled": true
    }
  }
}
`
		assert.Equal(t, expected, buf.String())
	})
}

func TestOutputFormatDescription(t *testing.T) {
	assert.True(t, strings.Contains(OutputFormatDescription, "pretty"))
	assert.True(t, strings.Contains(OutputFormatDescription, "json"))
	assert.True(t, strings.Contains(OutputFormatDescription, "yaml"))
	assert.True(t, strings.Contains(OutputFormatDescription, "toml"))
	assert.True(t, strings.Contains(OutputFormatDescription, "csv"))
	assert.True(t, strings.Contains(OutputFormatDescription, "tsv"))
	assert.True(t, strings.Contains(OutputFormatDescription, "env where supported"))
}

func TestFormatTableValue(t *testing.T) {
	assert.Equal(t, "-", FormatTableValue(""))
	assert.Equal(t, "-", FormatTableValue("  "))
	assert.Equal(t, "value", FormatTableValue("value"))
	assert.Equal(t, `value\|with\`+"`"+`markup`, FormatTableValue("value|with`markup"))
}
