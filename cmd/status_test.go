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

package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusRejectsPositionalArguments(t *testing.T) {
	statusCmd := newStatusCmd(ResolveRuntimeContext())
	err := statusCmd.Args(statusCmd, []string{"unexpected"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown command "unexpected"`)
	assert.Contains(t, err.Error(), "status")
}

func TestAuthStatusOutput(t *testing.T) {
	expiresAt := time.Date(2026, time.July, 29, 12, 34, 56, 0, time.UTC)
	result := authStatusOutput(&byteplus.AuthStatus{
		Authenticated: true,
		AuthType:      "user",
		ExpiresAt:     utils.FormatTimeLocal(expiresAt),
		Region:        "cn",
		Identity:      "user@example.com",
	})

	assert.Equal(t, authStatusResult{
		Authenticated: true,
		Region:        "cn",
		Identity:      "user@example.com",
		AuthType:      "user",
		ExpiresAt:     utils.FormatTimeLocal(expiresAt),
	}, result)
}

func TestAuthStatusOutputNil(t *testing.T) {
	assert.Equal(t, authStatusResult{}, authStatusOutput(nil))
}

func TestRunAuthStatusPrettyIncludesExpiration(t *testing.T) {
	var out bytes.Buffer
	expiresAt := time.Date(2026, time.July, 29, 12, 34, 56, 0, time.UTC)
	result := authStatusResult{
		Authenticated: true,
		Region:        "cn",
		Identity:      "user@example.com",
		ExpiresAt:     utils.FormatTimeLocal(expiresAt),
	}

	renderAuthStatus(&out, result)

	require.Equal(t,
		"Logged in to BytePlus (region cn) as user@example.com (expires at "+result.ExpiresAt+").\n",
		out.String(),
	)
}

func TestRenderNotLoggedInPretty(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, renderNotLoggedIn(&out, "pretty"))
	assert.Equal(t,
		"Not logged in to BytePlus.\nRun `byteplus-supabase-cli login` to authenticate.\n",
		out.String(),
	)
}

func TestRenderNotLoggedInJSON(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, renderNotLoggedIn(&out, "json"))
	assert.JSONEq(t, `{"authenticated":false}`, out.String())
}

func TestRenderAuthUnavailable(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var out bytes.Buffer
	require.NoError(t, renderAuthUnavailable(&out, "json"))
	assert.JSONEq(t, `{
		"authenticated": false,
		"auth_type": "unconfigured",
		"auth_source": "byteplus-console"
	}`, out.String())
}

func TestRunAuthStatusReportsUnconfiguredConsoleCredential(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var out bytes.Buffer
	require.NoError(t, runAuthStatus(context.Background(), &out, "json"))
	assert.JSONEq(t, `{"authenticated":false,"auth_type":"unconfigured","auth_source":"byteplus-console"}`, out.String())
}

func TestRunAuthStatusReportsAuthenticatedProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".byteplus"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, ".byteplus", "config.json"), []byte(`{
  "current": "default",
  "profiles": {
    "default": {
      "name": "default",
      "mode": "console-login",
      "region": "ap-southeast-1",
      "login-session": "session-1"
    }
  }
}`), 0o600))

	var jsonOut bytes.Buffer
	require.NoError(t, runAuthStatus(context.Background(), &jsonOut, "json"))
	assert.JSONEq(t, `{
		"authenticated": true,
		"region": "ap-southeast-1",
		"auth_type": "console-login",
		"auth_source": "profile"
	}`, jsonOut.String())

	var prettyOut bytes.Buffer
	require.NoError(t, runAuthStatus(context.Background(), &prettyOut, utils.OutputPretty))
	assert.Contains(t, prettyOut.String(), "Logged in to BytePlus")
	assert.Contains(t, prettyOut.String(), "region ap-southeast-1")
}
