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
	"context"
	"fmt"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/jackc/pgconn"
)

type BytePlusParams struct {
	Target      resources.ResourceContext
	WorkspaceID string
	BranchID    string
	ComputeID   string
	// ComputeID pins the connection to one compute node. When empty the
	// branch's primary Database compute is used, which is the only one a
	// single-node branch has; naming a node is how a read replica is reached.
}

func (p BytePlusParams) resourceTarget() resources.ResourceContext {
	target := p.Target
	if target.WorkspaceID == "" {
		target.WorkspaceID = p.WorkspaceID
	}
	if target.BranchID == "" {
		target.BranchID = p.BranchID
	}
	if target.ComputeID == "" {
		target.ComputeID = p.ComputeID
	}
	return target
}

// defaultAccountName / defaultDatabaseName are the names a Supabase-engine
// workspace always exposes. PostgreSQL-engine workspaces are provisioned with
// their own account and database (e.g. "aidb") and have no "postgres" entry, so
// these are only a fallback for when the branch cannot be enumerated.
const (
	defaultAccountName  = "postgres"
	defaultDatabaseName = "postgres"
	// accountListLimit is large enough to enumerate a branch in one page;
	// branches hold a handful of managed accounts and databases.
	accountListLimit = 100
)

// GetBytePlusURL resolves the managed Postgres URL for an explicit user request.
func GetBytePlusURL(ctx context.Context, client *byteplus.Client, params BytePlusParams) (string, error) {
	connectionURL, _, err := getBytePlusURLWithCompute(ctx, client, params)
	return connectionURL, err
}

func MaskConnectionString(value string, reveal bool) string {
	return utils.MaskConnectionString(value, reveal)
}

// getBytePlusURLWithCompute resolves the managed Postgres URL and also
// reports the compute node the URL was issued for. The compute ID is not part
// of the connection string: BytePG expects it as a "bytepg_compute_id" startup
// option, so callers that connect through the bytedpg driver need it alongside
// the URL.
func getBytePlusURLWithCompute(ctx context.Context, client *byteplus.Client, params BytePlusParams) (string, string, error) {
	branchID, computeID, err := resolveComputeID(ctx, client, params)
	if err != nil {
		return "", "", err
	}
	target := params.resourceTarget()
	accountName, databaseName := resolveAccountAndDatabase(ctx, client, target.WorkspaceID, branchID)
	result, err := client.DescribeDBAccountConnection(ctx, byteplus.DescribeDBAccountConnectionParams{
		WorkspaceID:  target.WorkspaceID,
		BranchID:     branchID,
		ComputeID:    computeID,
		AccountName:  accountName,
		DatabaseName: databaseName,
	})
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(result.ConnectionURL) == "" {
		return "", "", errors.New("database connection URL is empty")
	}
	return result.ConnectionURL, computeID, nil
}

// resolveComputeID honours an explicitly requested compute node, falling back
// to the branch's primary Database compute. An explicit node still needs the
// branch resolved, because the connection is requested per branch.
func resolveComputeID(ctx context.Context, client *byteplus.Client, params BytePlusParams) (branchID, computeID string, err error) {
	target := params.resourceTarget()
	if computeID = strings.TrimSpace(target.ComputeID); computeID == "" {
		return client.ResolvePrimaryDatabaseComputeID(ctx, target.WorkspaceID, target.BranchID)
	}
	branchID, err = client.ResolveDefaultBranchID(ctx, target.WorkspaceID, target.BranchID)
	if err != nil {
		return "", "", err
	}
	return branchID, computeID, nil
}

// BytePlusTarget carries everything needed to open a BytePG connection: the
// parsed connection string plus the two things BytePG takes outside it — the
// compute node to route to, and the workspace PSM.
type BytePlusTarget struct {
	Config    pgconn.Config
	ComputeID string
	// PSM is the workspace's service name ("aidap.workspace.<workspace-id>").
	// It serves two purposes: Consul service discovery for the connection, and
	// naming the identity a BytePG access token is minted against. When empty
	// the connection falls back to the host in the connection string.
	PSM string
}

// GetBytePlusTarget is GetBytePlusConfig plus the routing details the
// bytedpg driver needs to reach the right serverless compute node.
func GetBytePlusTarget(ctx context.Context, client *byteplus.Client, params BytePlusParams) (BytePlusTarget, error) {
	psm, err := ensurePostgreSQLEngine(ctx, client, params.resourceTarget().WorkspaceID)
	if err != nil {
		return BytePlusTarget{}, err
	}
	connectionURL, computeID, err := getBytePlusURLWithCompute(ctx, client, params)
	if err != nil {
		return BytePlusTarget{}, err
	}
	parsed, err := pgconn.ParseConfig(extractPostgresURL(connectionURL))
	if err != nil {
		return BytePlusTarget{}, errors.Errorf("failed to parse database connection string: %w", err)
	}
	fmt.Fprintln(utils.GetDebugLogger(), "Resolved workspace PSM:", psm)
	return BytePlusTarget{Config: *parsed, ComputeID: computeID, PSM: psm}, nil
}

// ensurePostgreSQLEngine verifies the target workspace runs the PostgreSQL
// engine. A Supabase-engine (or otherwise non-PostgreSQL) workspace is not
// supported by the direct-to-Postgres commands.
// It also reports the workspace's own PSM, which the caller needs to tell the
// user which identity to mint a BytePG access token for.
func ensurePostgreSQLEngine(ctx context.Context, client *byteplus.Client, workspaceID string) (string, error) {
	detail, err := client.DescribeWorkspaceDetail(ctx, workspaceID)
	if err != nil {
		return "", err
	}
	engine := detail.Workspace.EngineType
	// An empty engine type is treated as unknown rather than assumed
	// compatible: only an explicit PostgreSQL engine is allowed through.
	if engine != byteplus.EngineTypePostgreSQL {
		reported := engine
		if reported == "" {
			reported = "unknown"
		}
		return "", errors.Errorf("workspace %s uses the %s engine; this command is only supported on PostgreSQL-engine workspaces", workspaceID, reported)
	}
	return strings.TrimSpace(detail.Workspace.Organization.PSM), nil
}

// resolveAccountAndDatabase picks the account and database to request a
// connection for. The managed account/database names are not fixed across
// engines: a Supabase-engine branch exposes "postgres"/"postgres", while a
// PostgreSQL-engine branch is provisioned with its own names and rejects
// "postgres" with a 400. Enumerating the branch keeps both engines working;
// "postgres" is preferred when present so the Supabase path is unchanged, and
// the previous hardcoded pair remains the fallback when a branch cannot be
// listed (a listing failure should not mask the real connection error).
func resolveAccountAndDatabase(ctx context.Context, client *byteplus.Client, workspaceID, branchID string) (accountName, databaseName string) {
	accountName, databaseName = defaultAccountName, defaultDatabaseName
	if accounts, err := client.DescribeDBAccounts(ctx, byteplus.DescribeDBAccountsParams{
		WorkspaceID: workspaceID,
		BranchID:    branchID,
		Limit:       accountListLimit,
	}); err == nil {
		names := make([]string, 0, len(accounts.Accounts))
		for _, account := range accounts.Accounts {
			names = append(names, account.AccountName)
		}
		accountName = preferName(names, defaultAccountName)
	}
	if databases, err := client.DescribeDatabases(ctx, byteplus.DescribeDatabasesParams{
		WorkspaceID: workspaceID,
		BranchID:    branchID,
		Limit:       accountListLimit,
	}); err == nil {
		names := make([]string, 0, len(databases.Databases))
		for _, database := range databases.Databases {
			names = append(names, database.DatabaseName)
		}
		databaseName = preferName(names, defaultDatabaseName)
	}
	return accountName, databaseName
}

// preferName returns preferred when the branch exposes it, otherwise the first
// name it does expose. An empty list falls back to preferred.
func preferName(names []string, preferred string) string {
	var first string
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if strings.EqualFold(name, preferred) {
			return name
		}
		if first == "" {
			first = name
		}
	}
	if first == "" {
		return preferred
	}
	return first
}

func extractPostgresURL(connectionURL string) string {
	connectionURL = strings.TrimSpace(connectionURL)
	start := strings.Index(connectionURL, "postgresql://")
	if start < 0 {
		start = strings.Index(connectionURL, "postgres://")
	}
	if start < 0 {
		return connectionURL
	}
	connectionURL = connectionURL[start:]
	if end := strings.IndexAny(connectionURL, "'\" \t\r\n"); end >= 0 {
		connectionURL = connectionURL[:end]
	}
	return connectionURL
}
