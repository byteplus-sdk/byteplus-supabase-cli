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
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatabaseResourceTables(t *testing.T) {
	databaseTable := toDatabaseMarkdown([]databaseOutput{{
		WorkspaceID:   "workspace-1",
		BranchID:      "branch-1",
		DatabaseName:  "app",
		DatabaseOwner: "postgres",
		DatabaseDesc:  "primary database",
		CreateTime:    "2026-08-02T00:00:00Z",
		UpdateTime:    "2026-08-02T00:00:00Z",
	}})

	assert.Contains(t, databaseTable, "DATABASE NAME")
	assert.Contains(t, databaseTable, "`app`")
	assert.Contains(t, databaseTable, "`primary database`")
	assert.NotContains(t, databaseTable, "[{")

	accountTable := toAccountMarkdown([]accountOutput{{
		WorkspaceID: "workspace-1",
		BranchID:    "branch-1",
		AccountName: "app_user",
		AccountDesc: "application account",
		CreateTime:  "2026-08-02T00:00:00Z",
		UpdateTime:  "2026-08-02T00:00:00Z",
	}})

	assert.Contains(t, accountTable, "ACCOUNT NAME")
	assert.Contains(t, accountTable, "`app_user`")
	assert.Contains(t, accountTable, "`application account`")
	assert.NotContains(t, accountTable, "[{")
}

func TestDatabaseResourceTablesEscapePipes(t *testing.T) {
	table := toDatabaseMarkdown([]databaseOutput{{
		DatabaseName: "app|readonly",
		DatabaseDesc: "uses|replica",
	}})

	assert.Contains(t, table, "`app\\|readonly`")
	assert.Contains(t, table, "`uses\\|replica`")
	assert.Equal(t, 1, strings.Count(table, "app\\|readonly"))
}

func TestDatabaseResourceTablesRenderEmptyValuesAsDash(t *testing.T) {
	table := toAccountMarkdown([]accountOutput{
		{WorkspaceID: "workspace-1", BranchID: "branch-1", AccountName: "app_user"},
	})

	assert.NotContains(t, table, "``")
	assert.Contains(t, table, "`-`")
}

func TestConfirmDBResourceYesSkipsPrompt(t *testing.T) {
	viper.Set("YES", true)
	t.Cleanup(func() { viper.Set("YES", false) })

	require.NoError(t, confirmDBResource(commandByPath(newDBCmd(ResolveRuntimeContext()), "accounts", "delete"), "Delete account?"))
}

func TestDatabaseAPIConfigSetExamplesUseDistributionCLIName(t *testing.T) {
	apiConfigSet := commandByPath(newDBCmd(ResolveRuntimeContext()), "api-config", "set")
	assert.Contains(t, apiConfigSet.Example, "byteplus-supabase-cli db api-config set")
	assert.NotContains(t, apiConfigSet.Example, "  supabase db api-config set")
}

func TestDatabaseAccountsDoesNotExposePasswordRetrieval(t *testing.T) {
	for _, command := range commandByPath(newDBCmd(ResolveRuntimeContext()), "accounts").Commands() {
		assert.NotEqual(t, "show-password", command.Name())
	}
}

func TestOutputDBResourcesPrettyFallsBackForUnknownTypes(t *testing.T) {
	t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })
	utils.OutputFormat.Value = utils.OutputPretty

	var buf bytes.Buffer
	err := outputDBResourcesTo(&buf, struct {
		Name string
	}{Name: "compute-1"})

	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "{compute-1}")
}
