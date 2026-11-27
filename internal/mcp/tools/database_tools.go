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

package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/advisors"
	dbapiconfig "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/api_config"
	dbconnection "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/connection"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/query"
	dbresources "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/go-errors/errors"
)

// databaseTools registers the database group.
//
// Reuses the fork-specific db/query helpers (RunBytePlus / ExecuteBytePlus,
// which already return JSON) without touching upstream shared code. Read-only tools
// follow the same code path as execute_sql but run fixed SQL.
func databaseTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "execute_sql",
			title:       "Execute SQL",
			feature:     featureDatabase,
			mutating:    true,
			description: "Run arbitrary SQL against a Supabase branch's Postgres database and return the rows as JSON. Hidden in read-only mode — use the list_* tools for read-only access.",
		}, executeSQL),
		defineTool(meta{
			name:        "list_tables",
			title:       "List tables",
			feature:     featureDatabase,
			description: "List tables in one or more schemas (defaults to the public schema).",
		}, listTables),
		defineTool(meta{
			name:        "list_extensions",
			title:       "List extensions",
			feature:     featureDatabase,
			description: "List installed PostgreSQL extensions with their schema and version.",
		}, listExtensions),
		defineTool(meta{
			name:        "list_migrations",
			title:       "List migrations",
			feature:     featureDatabase,
			description: "List applied migrations from supabase_migrations.schema_migrations.",
		}, listMigrations),
		defineTool(meta{
			name:        "apply_migration",
			title:       "Apply migration",
			feature:     featureDatabase,
			mutating:    true,
			description: "Apply a named migration (DDL) and record it in supabase_migrations.schema_migrations.",
		}, applyMigration),
		defineTool(meta{
			name:        "get_database_connection_string",
			title:       "Get database connection string",
			feature:     featureDatabase,
			description: "Get the managed Postgres connection string for a workspace branch. Values are masked unless reveal is true.",
		}, getDatabaseConnectionString),
		defineTool(meta{
			name:        "get_database_api_config",
			title:       "Get database API config",
			feature:     featureDatabase,
			description: "Get DATA API (PostgREST) configuration for a workspace branch.",
		}, getDatabaseAPIConfig),
		defineTool(meta{
			name:        "get_database_advisors",
			title:       "Get database advisors",
			feature:     featureDatabase,
			description: "Run database security/performance advisors for a workspace branch and return matching issues.",
		}, getDatabaseAdvisors),
		defineTool(meta{
			name:        "set_database_api_config",
			title:       "Set database API config",
			feature:     featureDatabase,
			mutating:    true,
			description: "Merge values into the DATA API (PostgREST) configuration of a workspace branch. Omitted keys keep their current value.",
		}, setDatabaseAPIConfig),
		defineTool(meta{
			name:        "list_database_accounts",
			title:       "List database accounts",
			feature:     featureDatabase,
			description: "List a bounded page of Postgres database accounts in a Supabase branch. Use search, offset, and count for pagination.",
		}, listDatabaseAccounts),
		defineTool(meta{
			name:        "create_database_account",
			title:       "Create database account",
			feature:     featureDatabase,
			mutating:    true,
			description: "Create a login-capable Postgres database account in a Supabase branch. The password is sent to the branch data plane and is never returned.",
		}, createDatabaseAccount),
		defineTool(meta{
			name:        "delete_database_account",
			title:       "Delete database account",
			feature:     featureDatabase,
			mutating:    true,
			description: "Permanently delete a Postgres database account from a Supabase branch. Requires confirm=true.",
		}, deleteDatabaseAccount),
		defineTool(meta{
			name:        "reset_database_account_password",
			title:       "Reset database account password",
			feature:     featureDatabase,
			mutating:    true,
			description: "Set a new password for a Postgres database account in a Supabase branch. The password is never returned.",
		}, resetDatabaseAccountPassword),
		defineTool(meta{
			name:        "list_databases",
			title:       "List databases",
			feature:     featureDatabase,
			description: "List a bounded page of databases in a Supabase branch. Use search, offset, and count for pagination.",
		}, listDatabases),
		defineTool(meta{
			name:        "create_database",
			title:       "Create database",
			feature:     featureDatabase,
			mutating:    true,
			description: "Create a database in a Supabase branch, optionally assigning an owner account and description. Uses separate data-plane requests so CREATE DATABASE is not placed in a transaction with COMMENT.",
		}, createDatabase),
		defineTool(meta{
			name:        "delete_database",
			title:       "Delete database",
			feature:     featureDatabase,
			mutating:    true,
			description: "Permanently delete a database from a Supabase branch. Requires confirm=true.",
		}, deleteDatabase),
	}
}

// target is the workspace/branch selector shared by all database tools.
type target struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

type executeSQLInput struct {
	SQL         string `json:"sql" jsonschema:"SQL statement(s) to execute"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

type databaseConnectionStringInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Reveal      bool   `json:"reveal,omitempty" jsonschema:"return the full connection string including password; defaults to false"`
}

func getDatabaseConnectionString(ctx context.Context, p *policy, in databaseConnectionStringInput) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	url, err := dbconnection.GetBytePlusURL(ctx, client, dbconnection.BytePlusParams{
		WorkspaceID: workspaceID,
		BranchID:    strings.TrimSpace(in.BranchID),
	})
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id":      workspaceID,
		"connection_string": dbconnection.MaskConnectionString(url, in.Reveal),
		"masked":            !in.Reveal,
	})
}

type databaseAPIConfigInput struct {
	WorkspaceID string   `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string   `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Keys        []string `json:"keys,omitempty" jsonschema:"optional case-insensitive key filters"`
}

func getDatabaseAPIConfig(ctx context.Context, p *policy, in databaseAPIConfigInput) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	configMap, err := dbapiconfig.GetBytePlusConfigMap(ctx, client, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	delete(configMap, "config_source")
	if len(in.Keys) > 0 {
		filtered := make(map[string]interface{})
		for k, v := range configMap {
			for _, pattern := range in.Keys {
				if strings.Contains(strings.ToUpper(k), strings.ToUpper(strings.TrimSpace(pattern))) {
					filtered[k] = v
					break
				}
			}
		}
		configMap = filtered
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"config":       configMap,
	})
}

type setDatabaseAPIConfigInput struct {
	WorkspaceID string                 `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string                 `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Config      map[string]interface{} `json:"config" jsonschema:"DATA API configuration keys to merge into the current configuration"`
}

func setDatabaseAPIConfig(ctx context.Context, p *policy, in setDatabaseAPIConfigInput) (string, error) {
	if len(in.Config) == 0 {
		return "", errors.New("config is required and must contain at least one key")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	current, err := dbapiconfig.GetBytePlusConfigMap(ctx, client, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	merged := make(map[string]interface{}, len(current)+len(in.Config))
	for key, value := range current {
		merged[key] = value
	}
	for key, value := range in.Config {
		merged[key] = value
	}
	result, err := dbapiconfig.PatchBytePlusConfig(ctx, client, workspaceID, branchID, merged)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"config":       result,
	})
}

type databaseAdvisorsInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Type        string `json:"type,omitempty" jsonschema:"advisor type: all, security, or performance; defaults to all"`
	Level       string `json:"level,omitempty" jsonschema:"minimum issue level: info, warn, or error; defaults to warn"`
}

func getDatabaseAdvisors(ctx context.Context, p *policy, in databaseAdvisorsInput) (string, error) {
	advisorType := strings.TrimSpace(in.Type)
	if advisorType == "" {
		advisorType = "all"
	}
	if !contains(advisors.AllowedTypes, advisorType) {
		return "", errors.Errorf("unsupported advisor type %q", advisorType)
	}
	level := strings.TrimSpace(in.Level)
	if level == "" {
		level = "warn"
	}
	if !contains(advisors.AllowedLevels, level) {
		return "", errors.Errorf("unsupported advisor level %q", level)
	}
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	lints, err := advisors.GetBytePlusLints(ctx, client, workspaceID, strings.TrimSpace(in.BranchID), advisorType, level)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"issues":       lints,
		"count":        len(lints),
	})
}

type databaseResourceListInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Search      string `json:"search,omitempty" jsonschema:"optional case-insensitive resource name filter"`
	Count       int    `json:"count,omitempty" jsonschema:"maximum number of resources to return per page; omit or use 0 for the maximum page size (100)"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset (number of resources to skip); defaults to 0"`
}

type databaseAccountView struct {
	WorkspaceID string `json:"workspace_id"`
	BranchID    string `json:"branch_id"`
	AccountName string `json:"account_name"`
	Description string `json:"description,omitempty"`
}

type databaseView struct {
	WorkspaceID string `json:"workspace_id"`
	BranchID    string `json:"branch_id"`
	Name        string `json:"name"`
	Owner       string `json:"owner,omitempty"`
	Description string `json:"description,omitempty"`
}

func listDatabaseAccounts(ctx context.Context, p *policy, in databaseResourceListInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	accounts, total, err := dbresources.ListAccounts(
		ctx, client, workspaceID, branchID, strings.TrimSpace(in.Search), limit, in.Offset,
	)
	if err != nil {
		return "", err
	}
	items := make([]databaseAccountView, 0, len(accounts))
	for _, account := range accounts {
		items = append(items, databaseAccountView{
			WorkspaceID: account.WorkspaceID,
			BranchID:    account.BranchID,
			AccountName: account.AccountName,
			Description: account.AccountDesc,
		})
	}
	return toJSON(pagination.NewListOutput(items, in.Offset, len(items), total, limit))
}

type createDatabaseAccountInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	AccountName string `json:"account_name" jsonschema:"database account name"`
	Password    string `json:"password" jsonschema:"database account password"`
	Description string `json:"description,omitempty" jsonschema:"optional database account description"`
}

func createDatabaseAccount(ctx context.Context, p *policy, in createDatabaseAccountInput) (string, error) {
	accountName, password, err := validateDatabaseAccountInput(in.AccountName, in.Password)
	if err != nil {
		return "", err
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	description := strings.TrimSpace(in.Description)
	if err := dbresources.CreateAccount(ctx, client, workspaceID, branchID, accountName, password, description); err != nil {
		return "", err
	}
	return toJSON(databaseAccountView{
		WorkspaceID: workspaceID,
		BranchID:    branchID,
		AccountName: accountName,
		Description: description,
	})
}

type deleteDatabaseAccountInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	AccountName string `json:"account_name" jsonschema:"database account name to permanently delete"`
	Confirm     bool   `json:"confirm" jsonschema:"must be true to confirm permanent deletion"`
}

func deleteDatabaseAccount(ctx context.Context, p *policy, in deleteDatabaseAccountInput) (string, error) {
	accountName, err := requiredResourceName("account_name", in.AccountName)
	if err != nil {
		return "", err
	}
	if !in.Confirm {
		return "", errors.New("confirm must be true to delete a database account")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	if err := dbresources.DeleteAccount(ctx, client, workspaceID, branchID, accountName); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"account_name": accountName,
		"action":       "delete",
	})
}

type resetDatabaseAccountPasswordInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	AccountName string `json:"account_name" jsonschema:"database account name"`
	Password    string `json:"password" jsonschema:"new database account password"`
}

func resetDatabaseAccountPassword(ctx context.Context, p *policy, in resetDatabaseAccountPasswordInput) (string, error) {
	accountName, password, err := validateDatabaseAccountInput(in.AccountName, in.Password)
	if err != nil {
		return "", err
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	if err := dbresources.ResetAccountPassword(ctx, client, workspaceID, branchID, accountName, password); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"account_name": accountName,
		"action":       "reset_password",
	})
}

func listDatabases(ctx context.Context, p *policy, in databaseResourceListInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	databases, total, err := dbresources.ListDatabases(
		ctx, client, workspaceID, branchID, strings.TrimSpace(in.Search), limit, in.Offset,
	)
	if err != nil {
		return "", err
	}
	items := make([]databaseView, 0, len(databases))
	for _, database := range databases {
		items = append(items, databaseView{
			WorkspaceID: database.WorkspaceID,
			BranchID:    database.BranchID,
			Name:        database.DatabaseName,
			Owner:       database.DatabaseOwner,
			Description: database.DatabaseDesc,
		})
	}
	return toJSON(pagination.NewListOutput(items, in.Offset, len(items), total, limit))
}

type createDatabaseInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Name        string `json:"name" jsonschema:"database name"`
	Owner       string `json:"owner,omitempty" jsonschema:"optional owner database account"`
	Description string `json:"description,omitempty" jsonschema:"optional database description"`
}

func createDatabase(ctx context.Context, p *policy, in createDatabaseInput) (string, error) {
	name, err := requiredResourceName("name", in.Name)
	if err != nil {
		return "", err
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	owner := strings.TrimSpace(in.Owner)
	description := strings.TrimSpace(in.Description)
	if err := dbresources.CreateDatabase(ctx, client, workspaceID, branchID, name, owner, description); err != nil {
		return "", err
	}
	return toJSON(databaseView{
		WorkspaceID: workspaceID,
		BranchID:    branchID,
		Name:        name,
		Owner:       owner,
		Description: description,
	})
}

type deleteDatabaseInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Name        string `json:"name" jsonschema:"database name to permanently delete"`
	Confirm     bool   `json:"confirm" jsonschema:"must be true to confirm permanent deletion"`
}

func deleteDatabase(ctx context.Context, p *policy, in deleteDatabaseInput) (string, error) {
	name, err := requiredResourceName("name", in.Name)
	if err != nil {
		return "", err
	}
	if !in.Confirm {
		return "", errors.New("confirm must be true to delete a database")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return "", err
	}
	if err := dbresources.DropDatabase(ctx, client, workspaceID, branchID, name); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"name":         name,
		"action":       "delete",
	})
}

func requiredResourceName(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.Errorf("%s is required", field)
	}
	return value, nil
}

func validateDatabaseAccountInput(accountName, password string) (string, string, error) {
	accountName, err := requiredResourceName("account_name", accountName)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(password) == "" {
		return "", "", errors.New("password is required")
	}
	return accountName, password, nil
}

func contains(values []string, value string) bool {
	for _, current := range values {
		if current == value {
			return true
		}
	}
	return false
}

// executeSQL runs arbitrary SQL and is treated as a mutating tool: it is hidden in
// read-only mode — use list_tables / list_extensions / list_migrations for read-only
// access. pg-meta's read_only flag is unreliable, so instead of relying on it the
// tool is simply removed in read-only mode.
func executeSQL(ctx context.Context, p *policy, in executeSQLInput) (string, error) {
	if strings.TrimSpace(in.SQL) == "" {
		return "", errors.New("sql is required")
	}
	return runSQL(ctx, p, target{in.WorkspaceID, in.BranchID}, in.SQL, false)
}

type listTablesInput struct {
	Schemas     []string `json:"schemas,omitempty" jsonschema:"schemas to list tables from; defaults to [public]"`
	WorkspaceID string   `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string   `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func listTables(ctx context.Context, p *policy, in listTablesInput) (string, error) {
	schemas, err := normalizeSchemas(in.Schemas)
	if err != nil {
		return "", err
	}
	sql := fmt.Sprintf(`SELECT schemaname AS schema, tablename AS name
FROM pg_tables
WHERE schemaname IN ('%s')
ORDER BY schemaname, tablename`, strings.Join(schemas, "', '"))
	return runSQL(ctx, p, target{in.WorkspaceID, in.BranchID}, sql, true)
}

func listExtensions(ctx context.Context, p *policy, in target) (string, error) {
	const sql = `SELECT e.extname AS name, n.nspname AS schema, e.extversion AS version
FROM pg_extension e
JOIN pg_namespace n ON n.oid = e.extnamespace
ORDER BY e.extname`
	return runSQL(ctx, p, in, sql, true)
}

const migrationsExistSQL = `SELECT EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = 'supabase_migrations' AND table_name = 'schema_migrations'
) AS exists`

const migrationsSelectSQL = `SELECT version, name
FROM supabase_migrations.schema_migrations
ORDER BY version DESC`

func listMigrations(ctx context.Context, p *policy, in target) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID := strings.TrimSpace(in.BranchID)
	// Guard against the migrations table not existing: a direct query would fail at the
	// plan stage, so probe for existence first (raw, envelope-free JSON).
	raw, err := query.ExecuteBytePlus(ctx, client, query.BytePlusParams{
		Target:   resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID},
		SQL:      migrationsExistSQL,
		ReadOnly: true,
	})
	if err != nil {
		return "", err
	}
	var existRows []struct {
		Exists bool `json:"exists"`
	}
	if err := json.Unmarshal(raw, &existRows); err != nil {
		return "", errors.Errorf("failed to parse migrations probe: %w", err)
	}
	if len(existRows) == 0 || !existRows[0].Exists {
		return "[]", nil
	}
	var buf bytes.Buffer
	if err := query.RunBytePlus(ctx, client, query.BytePlusParams{
		Target:    resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID},
		SQL:       migrationsSelectSQL,
		ReadOnly:  true,
		Format:    "json",
		AgentMode: true,
	}, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

type applyMigrationInput struct {
	Name        string `json:"name" jsonschema:"migration name (used as the recorded label)"`
	Query       string `json:"query" jsonschema:"migration SQL (DDL) to apply"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func applyMigration(ctx context.Context, p *policy, in applyMigrationInput) (string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", errors.New("name is required")
	}
	if strings.TrimSpace(in.Query) == "" {
		return "", errors.New("query is required")
	}
	now := time.Now().UTC()
	version := now.Format("20060102150405") + fmt.Sprintf("%06d", now.Nanosecond()/1000)
	escapedName := strings.ReplaceAll(name, "'", "''")
	sql := fmt.Sprintf(`BEGIN;
CREATE SCHEMA IF NOT EXISTS supabase_migrations;
CREATE TABLE IF NOT EXISTS supabase_migrations.schema_migrations (
    version text PRIMARY KEY,
    name text NOT NULL,
    inserted_at timestamptz NOT NULL DEFAULT now()
);
%s
INSERT INTO supabase_migrations.schema_migrations (version, name)
VALUES ('%s', '%s')
ON CONFLICT (version) DO UPDATE SET name = EXCLUDED.name;
COMMIT;`, in.Query, version, escapedName)

	if _, err := runSQL(ctx, p, target{in.WorkspaceID, in.BranchID}, sql, false); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success": true,
		"message": fmt.Sprintf("Migration %s applied successfully", name),
		"version": version,
		"name":    name,
	})
}

// runSQL executes SQL via the database path and returns formatted JSON (with an injection-safe envelope).
// readOnly selects a read-only transaction.
func runSQL(ctx context.Context, p *policy, t target, sql string, readOnly bool) (string, error) {
	client, workspaceID, err := p.client(ctx, t.WorkspaceID)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := query.RunBytePlus(ctx, client, query.BytePlusParams{
		Target:    resources.ResourceContext{WorkspaceID: workspaceID, BranchID: strings.TrimSpace(t.BranchID)},
		SQL:       sql,
		ReadOnly:  readOnly,
		Format:    "json",
		AgentMode: true,
	}, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// normalizeSchemas validates and fills in the default schema list. Schema names are interpolated into SQL, so they must be plain identifiers.
func normalizeSchemas(schemas []string) ([]string, error) {
	if len(schemas) == 0 {
		return []string{"public"}, nil
	}
	out := make([]string, 0, len(schemas))
	for _, s := range schemas {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !isPlainIdent(s) {
			return nil, errors.Errorf("invalid schema name: %q", s)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, errors.New("at least one schema is required")
	}
	return out, nil
}

func isPlainIdent(s string) bool {
	for _, r := range s {
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
