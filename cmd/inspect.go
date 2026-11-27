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

// Copyright (c) 2021 Supabase, Inc. and contributors
//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

package cmd

import (
	"context"
	"database/sql"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/bytedpg"
	dbconnection "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/connection"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/bloat"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/blocking"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/calls"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/db_stats"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/index_stats"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/locks"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/long_running_queries"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/outliers"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/replication_slots"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/role_stats"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/table_stats"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/traffic_profile"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/vacuum_stats"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	inspectCmd = &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "inspect",
		Short:   "Tools to inspect your workspace",
	}

	inspectDBCmd = &cobra.Command{
		Use:   "db",
		Short: "Tools to inspect your Supabase database",
	}

	inspectDBStatsCmd = &cobra.Command{
		Use:     "db-stats",
		Short:   "Show stats such as cache hit rates, total sizes, and WAL size",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, db_stats.Run)
		},
	}

	inspectReplicationSlotsCmd = &cobra.Command{
		Use:     "replication-slots",
		Short:   "Show information about replication slots on the database",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, replication_slots.Run)
		},
	}

	inspectLocksCmd = &cobra.Command{
		Use:     "locks",
		Short:   "Show queries which have taken out an exclusive lock on a relation",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, locks.Run)
		},
	}

	inspectBlockingCmd = &cobra.Command{
		Use:     "blocking",
		Short:   "Show queries that are holding locks and the queries that are waiting for them to be released",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, blocking.Run)
		},
	}

	inspectOutliersCmd = &cobra.Command{
		Use:     "outliers",
		Short:   "Show queries from pg_stat_statements ordered by total execution time",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, outliers.Run)
		},
	}

	inspectCallsCmd = &cobra.Command{
		Use:     "calls",
		Short:   "Show queries from pg_stat_statements ordered by total times called",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, calls.Run)
		},
	}

	inspectIndexStatsCmd = &cobra.Command{
		Use:     "index-stats",
		Short:   "Show combined index size, usage percent, scan counts, and unused status",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, index_stats.Run)
		},
	}

	inspectLongRunningQueriesCmd = &cobra.Command{
		Use:     "long-running-queries",
		Short:   "Show currently running queries running for longer than 5 minutes",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, long_running_queries.Run)
		},
	}

	inspectBloatCmd = &cobra.Command{
		Use:     "bloat",
		Short:   "Estimates space allocated to a relation that is full of dead tuples",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, bloat.Run)
		},
	}

	inspectRoleStatsCmd = &cobra.Command{
		Use:     "role-stats",
		Short:   "Show information about roles on the database",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, role_stats.Run)
		},
	}

	inspectVacuumStatsCmd = &cobra.Command{
		Use:     "vacuum-stats",
		Short:   "Show statistics related to vacuum operations per table",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, vacuum_stats.Run)
		},
	}

	inspectTableStatsCmd = &cobra.Command{
		Use:     "table-stats",
		Short:   "Show combined table size, index size, and estimated row count",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, table_stats.Run)
		},
	}

	inspectTrafficProfileCmd = &cobra.Command{
		Use:     "traffic-profile",
		Short:   "Show read/write activity ratio for tables based on block I/O operations",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, traffic_profile.Run)
		},
	}

	inspectCacheHitCmd = &cobra.Command{
		Deprecated: `use "db-stats" instead.`,
		Use:        "cache-hit",
		Short:      "Show cache hit rates for tables and indices",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, db_stats.Run)
		},
	}

	inspectIndexUsageCmd = &cobra.Command{
		Deprecated: `use "index-stats" instead.`,
		Use:        "index-usage",
		Short:      "Show information about the efficiency of indexes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, index_stats.Run)
		},
	}

	inspectTotalIndexSizeCmd = &cobra.Command{
		Deprecated: `use "index-stats" instead.`,
		Use:        "total-index-size",
		Short:      "Show total size of all indexes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, index_stats.Run)
		},
	}

	inspectIndexSizesCmd = &cobra.Command{
		Deprecated: `use "index-stats" instead.`,
		Use:        "index-sizes",
		Short:      "Show index sizes of individual indexes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, index_stats.Run)
		},
	}

	inspectTableSizesCmd = &cobra.Command{
		Deprecated: `use "table-stats" instead.`,
		Use:        "table-sizes",
		Short:      "Show table sizes of individual tables without their index sizes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, table_stats.Run)
		},
	}

	inspectTableIndexSizesCmd = &cobra.Command{
		Deprecated: `use "table-stats" instead.`,
		Use:        "table-index-sizes",
		Short:      "Show index sizes of individual tables",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, table_stats.Run)
		},
	}

	inspectTotalTableSizesCmd = &cobra.Command{
		Deprecated: `use "table-stats" instead.`,
		Use:        "total-table-sizes",
		Short:      "Show total table sizes, including table index sizes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, table_stats.Run)
		},
	}

	inspectUnusedIndexesCmd = &cobra.Command{
		Deprecated: `use "index-stats" instead.`,
		Use:        "unused-indexes",
		Short:      "Show indexes with low usage",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, index_stats.Run)
		},
	}

	inspectTableRecordCountsCmd = &cobra.Command{
		Deprecated: `use "table-stats" instead.`,
		Use:        "table-record-counts",
		Short:      "Show estimated number of rows per table",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, index_stats.Run)
		},
	}

	inspectSeqScansCmd = &cobra.Command{
		Deprecated: `use "index-stats" instead.`,
		Use:        "seq-scans",
		Short:      "Show number of sequential scans recorded against all tables",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, index_stats.Run)
		},
	}

	inspectRoleConfigsCmd = &cobra.Command{
		Deprecated: `use "role-stats" instead.`,
		Use:        "role-configs",
		Short:      "Show configuration settings for database roles when they have been modified",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, role_stats.Run)
		},
	}

	inspectRoleConnectionsCmd = &cobra.Command{
		Deprecated: `use "role-stats" instead.`,
		Use:        "role-connections",
		Short:      "Show number of active connections for all database roles",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspectByDbConfig(cmd, role_stats.Run)
		},
	}

	outputDir          string
	inspectDBBranchID  string
	inspectDBComputeID string

	reportCmd = &cobra.Command{
		Use:     "report",
		Short:   "Generate a CSV output for all inspect commands",
		PreRunE: preRunBytePlusInspect,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBytePlusInspect(cmd, func(ctx context.Context, db *sql.DB, database string, fsys afero.Fs) error {
				return inspect.Report(ctx, outputDir, db, database, fsys)
			})
		},
	}
)

// inspectRunner queries an already-connected database. Connecting is the
// caller's job so that every subcommand shares one bytedpg connection setup.
type inspectRunner func(context.Context, *sql.DB, string, afero.Fs) error

func preRunBytePlusInspect(cmd *cobra.Command, args []string) error {
	commandFlags := cmd.Flags()
	direct := commandFlags.Changed("db-url")
	linked := commandFlags.Changed("linked")
	workspace := commandFlags.Changed("workspace-id")
	branch := commandFlags.Changed("branch-id")
	if direct && (linked || workspace || branch) {
		return utils.NewValidationError("--db-url cannot be combined with --linked, --workspace-id, or --branch-id")
	}
	if linked && workspace {
		return utils.NewValidationError("--linked cannot be combined with --workspace-id")
	}
	if direct {
		return nil
	}
	return loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to inspect?")
}

func runBytePlusInspect(cmd *cobra.Command, runner inspectRunner) error {
	ctx := cmd.Context()
	config := flags.DbConfig
	if !cmd.Flags().Changed("db-url") {
		fsys := afero.NewOsFs()
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		client := byteplus.NewClient(cfg)
		target, err := (resources.Resolver{Client: client}).Resolve(ctx, resources.ResourceContext{
			WorkspaceID: flags.Target.WorkspaceID,
			BranchID:    inspectDBBranchID,
			ComputeID:   inspectDBComputeID,
		}, resources.ResourceRequirement{
			Workspace: resources.Required,
			Branch:    resources.Optional,
			Compute:   resources.Optional,
		})
		if err != nil {
			return err
		}
		detail, err := client.DescribeWorkspaceDetail(ctx, target.WorkspaceID)
		if err != nil {
			return err
		}
		if detail.Workspace.EngineType == byteplus.EngineTypeSupabase {
			access, err := client.ResolveSupabasePgMetaAccess(ctx, target.WorkspaceID, target.BranchID, "inspect")
			if err != nil {
				return err
			}
			db, err := inspect.OpenSupabaseDB(ctx, access)
			if err != nil {
				return err
			}
			defer db.Close()
			return runner(ctx, db, "postgres", fsys)
		}
		dbTarget, err := dbconnection.GetBytePlusTarget(ctx, client, dbconnection.BytePlusParams{
			Target: target,
		})
		if err != nil {
			return err
		}
		config = dbTarget.Config
	}
	db, err := bytedpg.Open(ctx, config)
	if err != nil {
		return err
	}
	defer db.Close()
	return runner(ctx, db, config.Database, afero.NewOsFs())
}

// runInspectByDbConfig serves the deprecated aliases. They never resolved a
// workspace, so they keep connecting to whatever flags.DbConfig holds.
func runInspectByDbConfig(cmd *cobra.Command, runner inspectRunner) error {
	ctx := cmd.Context()
	db, err := bytedpg.Open(ctx, flags.DbConfig)
	if err != nil {
		return err
	}
	defer db.Close()
	return runner(ctx, db, flags.DbConfig.Database, afero.NewOsFs())
}

func addBytePlusInspectFlags(cmd *cobra.Command) {
	commandFlags := cmd.Flags()
	commandFlags.StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	commandFlags.StringVar(&inspectDBBranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	commandFlags.StringVar(&inspectDBComputeID, "compute-id", "", "Compute node to inspect. Defaults to the branch's primary database compute.")
}

func isBytePlusInspectCommand(cmd *cobra.Command) bool {
	switch cmd {
	case inspectDBStatsCmd,
		inspectReplicationSlotsCmd,
		inspectLocksCmd,
		inspectBlockingCmd,
		inspectOutliersCmd,
		inspectCallsCmd,
		inspectIndexStatsCmd,
		inspectLongRunningQueriesCmd,
		inspectBloatCmd,
		inspectRoleStatsCmd,
		inspectVacuumStatsCmd,
		inspectTableStatsCmd,
		inspectTrafficProfileCmd,
		reportCmd:
		return true
	default:
		return false
	}
}

func addAllBytePlusInspectFlags() {
	for _, cmd := range []*cobra.Command{
		inspectDBStatsCmd,
		inspectReplicationSlotsCmd,
		inspectLocksCmd,
		inspectBlockingCmd,
		inspectOutliersCmd,
		inspectCallsCmd,
		inspectIndexStatsCmd,
		inspectLongRunningQueriesCmd,
		inspectBloatCmd,
		inspectRoleStatsCmd,
		inspectVacuumStatsCmd,
		inspectTableStatsCmd,
		inspectTrafficProfileCmd,
	} {
		addBytePlusInspectFlags(cmd)
	}
	addBytePlusInspectFlags(reportCmd)
}

func registerInspectCommands() {
	inspectFlags := inspectCmd.PersistentFlags()
	inspectFlags.String("db-url", "", "Inspect the database specified by the connection string (must be percent-encoded).")
	inspectFlags.Bool("linked", true, "Use the linked workspace when --db-url is omitted.")
	// Original Supabase local stack mode is not exposed in the BytePlus CLI:
	// inspectFlags.Bool("local", false, "Inspect the local database.")
	inspectCmd.MarkFlagsMutuallyExclusive("db-url", "linked")
	inspectBase := CommandSpec{
		Plane:    PlaneData,
		Mutation: MutationReadOnly,
		Resources: resources.ResourceRequirement{
			Project:   resources.Required,
			Workspace: resources.Required,
			Branch:    resources.Optional,
		},
	}
	ApplyCommandSpec(inspectCmd, inspectBase)
	ApplyCommandSpec(inspectDBCmd, inspectBase)
	addAllBytePlusInspectFlags()
	addSpecCommands(inspectDBCmd, []specCommand{
		{inspectReplicationSlotsCmd, inspectBase},
		{inspectIndexStatsCmd, inspectBase},
		{inspectLocksCmd, inspectBase},
		{inspectBlockingCmd, inspectBase},
		{inspectOutliersCmd, inspectBase},
		{inspectCallsCmd, inspectBase},
		{inspectLongRunningQueriesCmd, inspectBase},
		{inspectBloatCmd, inspectBase},
		{inspectVacuumStatsCmd, inspectBase},
	})
	addSpecCommands(inspectDBCmd, []specCommand{
		{inspectTableStatsCmd, inspectBase},
		{inspectTrafficProfileCmd, inspectBase},
		{inspectRoleStatsCmd, inspectBase},
		{inspectDBStatsCmd, inspectBase},
	})
	// DEPRECATED
	addSpecCommands(inspectDBCmd, []specCommand{
		{inspectCacheHitCmd, inspectBase},
		{inspectIndexUsageCmd, inspectBase},
		{inspectSeqScansCmd, inspectBase},
		{inspectUnusedIndexesCmd, inspectBase},
		{inspectTotalTableSizesCmd, inspectBase},
		{inspectTableIndexSizesCmd, inspectBase},
		{inspectTotalIndexSizeCmd, inspectBase},
		{inspectIndexSizesCmd, inspectBase},
		{inspectTableSizesCmd, inspectBase},
		{inspectTableRecordCountsCmd, inspectBase},
		{inspectRoleConfigsCmd, inspectBase},
		{inspectRoleConnectionsCmd, inspectBase},
	})
	inspectCmd.AddCommand(inspectDBCmd)
	reportCmd.Flags().StringVar(&outputDir, "output-dir", ".", "Path to save CSV files in")
	ApplyCommandSpec(reportCmd, inspectBase)
	addSpecCommands(inspectCmd, []specCommand{{reportCmd, inspectBase}})
	// inspect db is PostgreSQL-only and is not exposed by this Supabase-only CLI.
}
