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
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"
)

var (
	dbResourceBranchID    string
	dbResourceSearch      string
	dbResourceLimit       int
	dbResourceOffset      int
	dbResourceOwner       string
	dbResourceDescription string
	dbResourcePassword    string
)

type dbResourceCommandSet struct {
	databases            *cobra.Command
	databaseList         *cobra.Command
	databaseCreate       *cobra.Command
	databaseDelete       *cobra.Command
	accounts             *cobra.Command
	accountList          *cobra.Command
	accountCreate        *cobra.Command
	accountDelete        *cobra.Command
	accountResetPassword *cobra.Command
}

func newDBResourceCommandSet() dbResourceCommandSet {
	var (
		databases = &cobra.Command{
			Use:   "databases",
			Short: "Manage databases in a Supabase branch",
		}
		databaseList = &cobra.Command{
			Use:   "list",
			Short: "List databases in a Supabase branch",
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := validateBytePlusPageFlags(dbResourceLimit, dbResourceOffset, false); err != nil {
					return err
				}
				limit := normalizeBytePlusPageLimit(dbResourceLimit)
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				databases, total, err := resources.ListDatabases(cmd.Context(), client, flags.Target.WorkspaceID, branchID, dbResourceSearch, limit, dbResourceOffset)
				if err != nil {
					return err
				}
				items := make([]databaseOutput, 0, len(databases))
				for _, database := range databases {
					items = append(items, mapDatabaseOutput(database))
				}
				return outputDBList(items, "databases", dbResourceOffset, len(items), total, limit)
			},
		}
		databaseCreate = &cobra.Command{
			Use:   "create <database-name>",
			Short: "Create a database in a Supabase branch",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				if err := resources.CreateDatabase(cmd.Context(), client, flags.Target.WorkspaceID, branchID, args[0], dbResourceOwner, dbResourceDescription); err != nil {
					return err
				}
				return outputDBResources(mapDatabaseOutput(byteplus.Database{
					WorkspaceID: flags.Target.WorkspaceID, BranchID: branchID, DatabaseName: args[0],
					DatabaseOwner: dbResourceOwner, DatabaseDesc: dbResourceDescription,
				}))
			},
		}
		databaseDelete = &cobra.Command{
			Use:   "delete <database-name>",
			Short: "Delete a database from a Supabase branch",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				if err := confirmDBResource(cmd, fmt.Sprintf("Delete database %s?", args[0])); err != nil {
					return err
				}
				return resources.DropDatabase(cmd.Context(), client, flags.Target.WorkspaceID, branchID, args[0])
			},
		}

		accounts = &cobra.Command{
			Use:   "accounts",
			Short: "Manage database accounts in a Supabase branch",
		}
		accountList = &cobra.Command{
			Use:   "list",
			Short: "List database accounts in a Supabase branch",
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := validateBytePlusPageFlags(dbResourceLimit, dbResourceOffset, false); err != nil {
					return err
				}
				limit := normalizeBytePlusPageLimit(dbResourceLimit)
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				accounts, total, err := resources.ListAccounts(cmd.Context(), client, flags.Target.WorkspaceID, branchID, dbResourceSearch, limit, dbResourceOffset)
				if err != nil {
					return err
				}
				items := make([]accountOutput, 0, len(accounts))
				for _, account := range accounts {
					items = append(items, mapAccountOutput(account))
				}
				return outputDBList(items, "database accounts", dbResourceOffset, len(items), total, limit)
			},
		}
		accountCreate = &cobra.Command{
			Use:   "create <account-name>",
			Short: "Create a database account in a Supabase branch",
			Args:  cobra.ExactArgs(1),
			PreRunE: func(cmd *cobra.Command, args []string) error {
				return requirePassword("create")
			},
			RunE: func(cmd *cobra.Command, args []string) error {
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				if err := resources.CreateAccount(cmd.Context(), client, flags.Target.WorkspaceID, branchID, args[0], dbResourcePassword, dbResourceDescription); err != nil {
					return err
				}
				return outputDBResources(mapAccountOutput(byteplus.DBAccount{
					WorkspaceID: flags.Target.WorkspaceID, BranchID: branchID, AccountName: args[0],
					AccountDesc: dbResourceDescription,
				}))
			},
		}
		accountDelete = &cobra.Command{
			Use:   "delete <account-name>",
			Short: "Delete a database account from a Supabase branch",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				if err := confirmDBResource(cmd, fmt.Sprintf("Delete database account %s?", args[0])); err != nil {
					return err
				}
				return resources.DeleteAccount(cmd.Context(), client, flags.Target.WorkspaceID, branchID, args[0])
			},
		}
		accountResetPassword = &cobra.Command{
			Use:   "reset-password <account-name>",
			Short: "Reset a database account password",
			Args:  cobra.ExactArgs(1),
			PreRunE: func(cmd *cobra.Command, args []string) error {
				return requirePassword("reset-password")
			},
			RunE: func(cmd *cobra.Command, args []string) error {
				client, branchID, err := dbResourceClient(cmd)
				if err != nil {
					return err
				}
				return resources.ResetAccountPassword(cmd.Context(), client, flags.Target.WorkspaceID, branchID, args[0], dbResourcePassword)
			},
		}
	)
	return dbResourceCommandSet{
		databases:            databases,
		databaseList:         databaseList,
		databaseCreate:       databaseCreate,
		databaseDelete:       databaseDelete,
		accounts:             accounts,
		accountList:          accountList,
		accountCreate:        accountCreate,
		accountDelete:        accountDelete,
		accountResetPassword: accountResetPassword,
	}
}

func dbResourceClient(cmd *cobra.Command) (*byteplus.Client, string, error) {
	if strings.TrimSpace(flags.Target.WorkspaceID) == "" {
		return nil, "", errors.New("missing workspace id. Supply --workspace-id.")
	}
	cfg, err := byteplus.LoadConfigFromEnv()
	if err != nil {
		return nil, "", err
	}
	client := byteplus.NewWriteClient(cfg)
	branchID, err := client.ResolveDefaultBranchID(cmd.Context(), flags.Target.WorkspaceID, dbResourceBranchID)
	if err != nil {
		return nil, "", err
	}
	return client, branchID, nil
}

func outputDBResources(value interface{}) error {
	return outputDBResourcesTo(os.Stdout, value)
}

func outputDBResourcesTo(w io.Writer, value interface{}) error {
	if utils.OutputFormat.Value == utils.OutputPretty {
		switch resource := value.(type) {
		case databaseOutput:
			return utils.RenderTable(toDatabaseMarkdown([]databaseOutput{resource}))
		case accountOutput:
			return utils.RenderTable(toAccountMarkdown([]accountOutput{resource}))
		default:
			_, err := fmt.Fprintf(w, "%v\n", value)
			return err
		}
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, w, value)
}

type databaseOutput struct {
	WorkspaceID   string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
	BranchID      string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
	DatabaseName  string `json:"database_name" toml:"database_name" yaml:"database_name"`
	DatabaseOwner string `json:"database_owner" toml:"database_owner" yaml:"database_owner"`
	DatabaseDesc  string `json:"database_desc" toml:"database_desc" yaml:"database_desc"`
	CreateTime    string `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime    string `json:"update_time" toml:"update_time" yaml:"update_time"`
}

type accountOutput struct {
	WorkspaceID string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
	BranchID    string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
	AccountName string `json:"account_name" toml:"account_name" yaml:"account_name"`
	AccountDesc string `json:"account_desc" toml:"account_desc" yaml:"account_desc"`
	CreateTime  string `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime  string `json:"update_time" toml:"update_time" yaml:"update_time"`
}

func mapDatabaseOutput(database byteplus.Database) databaseOutput {
	return databaseOutput{
		WorkspaceID:   database.WorkspaceID,
		BranchID:      database.BranchID,
		DatabaseName:  database.DatabaseName,
		DatabaseOwner: database.DatabaseOwner,
		DatabaseDesc:  database.DatabaseDesc,
		CreateTime:    database.CreateTime,
		UpdateTime:    database.UpdateTime,
	}
}

func mapAccountOutput(account byteplus.DBAccount) accountOutput {
	return accountOutput{
		WorkspaceID: account.WorkspaceID,
		BranchID:    account.BranchID,
		AccountName: account.AccountName,
		AccountDesc: account.AccountDesc,
		CreateTime:  account.CreateTime,
		UpdateTime:  account.UpdateTime,
	}
}

func outputDBList(items any, noun string, offset, count, total, limit int) error {
	if utils.OutputFormat.Value == utils.OutputPretty {
		var err error
		switch resources := items.(type) {
		case []databaseOutput:
			err = utils.RenderTable(toDatabaseMarkdown(resources))
		case []accountOutput:
			err = utils.RenderTable(toAccountMarkdown(resources))
		default:
			err = errors.Errorf("unsupported database resource list output type %T", items)
		}
		if err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, noun, "", offset, count, total, limit)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(items, offset, count, total, limit))
}

func toDatabaseMarkdown(databases []databaseOutput) string {
	var table strings.Builder
	table.WriteString(`|WORKSPACE ID|BRANCH ID|DATABASE NAME|DATABASE OWNER|DESCRIPTION|CREATED AT|UPDATED AT|
|-|-|-|-|-|-|-|
`)
	for _, database := range databases {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			utils.FormatTableValue(database.WorkspaceID),
			utils.FormatTableValue(database.BranchID),
			utils.FormatTableValue(database.DatabaseName),
			utils.FormatTableValue(database.DatabaseOwner),
			utils.FormatTableValue(database.DatabaseDesc),
			utils.FormatTableValue(database.CreateTime),
			utils.FormatTableValue(database.UpdateTime),
		)
	}
	return table.String()
}

func toAccountMarkdown(accounts []accountOutput) string {
	var table strings.Builder
	table.WriteString(`|WORKSPACE ID|BRANCH ID|ACCOUNT NAME|DESCRIPTION|CREATED AT|UPDATED AT|
|-|-|-|-|-|-|
`)
	for _, account := range accounts {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			utils.FormatTableValue(account.WorkspaceID),
			utils.FormatTableValue(account.BranchID),
			utils.FormatTableValue(account.AccountName),
			utils.FormatTableValue(account.AccountDesc),
			utils.FormatTableValue(account.CreateTime),
			utils.FormatTableValue(account.UpdateTime),
		)
	}
	return table.String()
}

func confirmDBResource(cmd *cobra.Command, message string) error {
	if viper.GetBool("YES") {
		return nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return utils.NewValidationError("missing required flag: --yes")
	}
	ok, err := utils.NewConsole().PromptYesNo(cmd.Context(), message, false)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New(context.Canceled)
	}
	return nil
}

func requirePassword(operation string) error {
	if strings.TrimSpace(dbResourcePassword) == "" {
		return utils.ValidationErrorf("missing required flag: --password for db accounts %s", operation)
	}
	return nil
}
