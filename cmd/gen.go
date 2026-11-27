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
	"encoding/json"
	"os"
	"strings"
	"time"

	env "github.com/Netflix/go-env"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/gen/bearerjwt"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/gen/signingkeys"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/gen/types"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/legacy/keys"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/config"
	"github.com/go-errors/errors"
	"github.com/go-viper/mapstructure/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	schema            []string
	genKeysCmd        *cobra.Command
	keyNames          keys.CustomName
	genTypesBranchID  string
	postgrestV9Compat bool
	appendKeys        bool
	claims            config.CustomClaims
	expiry            time.Time
	validFor          time.Duration
	payload           string
)

func newGenCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	var (
		genCmd = &cobra.Command{
			GroupID: groupLocalDev,
			Use:     "gen",
			Short:   "Run code generation tools",
		}

		genKeysCmd = &cobra.Command{
			Deprecated: `use "gen signing-key" instead.`,
			Use:        "keys",
			Short:      "Generate keys for preview branch",
			PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
				es, err := env.EnvironToEnvSet(override)
				if err != nil {
					return err
				}
				if err := env.Unmarshal(es, &keyNames); err != nil {
					return err
				}
				return cmd.Root().PersistentPreRunE(cmd, args)
			},
			RunE: func(cmd *cobra.Command, args []string) error {
				format := utils.OutputFormat.Value
				if format == utils.OutputPretty {
					format = utils.OutputEnv
				}
				return keys.Run(cmd.Context(), flags.Target.WorkspaceID, format, keyNames, afero.NewOsFs())
			},
		}

		lang = utils.EnumFlag{
			Allowed: []string{
				types.LangTypescript,
				types.LangGo,
				types.LangSwift,
			},
			Value: types.LangTypescript,
		}
		swiftAccessControl = utils.EnumFlag{
			Allowed: []string{
				types.SwiftInternalAccessControl,
				types.SwiftPublicAccessControl,
			},
			Value: types.SwiftInternalAccessControl,
		}

		genTypesCmd = &cobra.Command{
			Use:   "types",
			Short: "Generate types from Postgres schema",
			PreRunE: func(cmd *cobra.Command, args []string) error {
				commandFlags := cmd.Flags()
				linked := commandFlags.Changed("linked")
				workspace := commandFlags.Changed("workspace-id")
				if linked && workspace {
					return utils.NewValidationError("--linked cannot be combined with --workspace-id")
				}
				// Legacy commands specify language using arg, eg. gen types typescript
				if len(args) > 0 && args[0] != types.LangTypescript && !cmd.Flags().Changed("lang") {
					return utils.NewValidationError("use --lang flag to specify the typegen language")
				}
				if postgrestV9Compat && lang.Value != types.LangTypescript {
					return utils.NewValidationError("--postgrest-v9-compat is supported only with --lang typescript")
				}
				if commandFlags.Changed("swift-access-control") && lang.Value != types.LangSwift {
					return utils.NewValidationError("--swift-access-control is supported only with --lang swift")
				}
				return loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to generate types for?")
			},
			RunE: func(cmd *cobra.Command, args []string) error {
				ctx := cmd.Context()
				if err := flags.LoadConfig(afero.NewOsFs()); err != nil {
					return err
				}
				cfg, err := byteplus.LoadConfigFromEnv()
				if err != nil {
					return err
				}
				return types.RunBytePlus(ctx, byteplus.NewClient(cfg), types.BytePlusParams{
					WorkspaceID:        flags.Target.WorkspaceID,
					BranchID:           genTypesBranchID,
					Lang:               lang.Value,
					Schemas:            schema,
					PostgrestV9Compat:  postgrestV9Compat,
					SwiftAccessControl: swiftAccessControl.Value,
				}, os.Stdout)
			},
			Example: `  byteplus-supabase-cli gen types --linked --lang typescript
  byteplus-supabase-cli gen types --workspace-id workspace-id --lang go --schema public
  byteplus-supabase-cli gen types --workspace-id workspace-id --lang swift --swift-access-control public`,
		}

		algorithm = utils.EnumFlag{
			Allowed: signingkeys.GetSupportedAlgorithms(),
			Value:   string(config.AlgES256),
		}

		genSigningKeyCmd = &cobra.Command{
			Use:   "signing-key",
			Short: "Generate a JWT signing key",
			Long: `Securely generate a private JWT signing key for use in the CLI or to import in the dashboard.

Supported algorithms:
	ES256 - ECDSA with P-256 curve and SHA-256 (recommended)
	RS256 - RSA with SHA-256
`,
			RunE: func(cmd *cobra.Command, args []string) error {
				return signingkeys.Run(cmd.Context(), algorithm.Value, appendKeys, afero.NewOsFs())
			},
		}

		genJWTCmd = &cobra.Command{
			Use:   "bearer-jwt",
			Short: "Generate a Bearer Auth JWT for accessing Data API",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				custom := jwt.MapClaims{}
				if err := parseClaims(custom); err != nil {
					return err
				}
				return bearerjwt.Run(cmd.Context(), custom, os.Stdout, afero.NewOsFs())
			},
		}
	)
	typeFlags := genTypesCmd.Flags()
	// BytePlus CLI does not support Supabase local stack type generation:
	// typeFlags.Bool("local", false, "Generate types from the local dev database.")
	typeFlags.Bool("linked", false, "Use the linked workspace when --workspace-id is omitted.")
	// Original --db-url mode starts a local postgres-meta container; BytePlus
	// type generation uses the deployed branch postgres-meta service instead:
	// typeFlags.String("db-url", "", "Generate types from a database url.")
	typeFlags.StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Supabase workspace ID. Prompts for one when omitted.")
	typeFlags.StringVar(&genTypesBranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	genTypesCmd.MarkFlagsMutuallyExclusive("linked", "workspace-id")
	typeFlags.Var(&lang, "lang", "Output language of the generated types.")
	typeFlags.StringSliceVarP(&schema, "schema", "s", []string{}, "Comma separated list of schema to include.")
	typeFlags.Var(&swiftAccessControl, "swift-access-control", "Access control for Swift generated types.")
	typeFlags.BoolVar(&postgrestV9Compat, "postgrest-v9-compat", false, "Generate types compatible with PostgREST v9 and below.")
	// Original query timeout applies only to the local postgres-meta container path:
	// typeFlags.DurationVar(&queryTimeout, "query-timeout", time.Second*15, "Maximum timeout allowed for the database query.")
	genBase := CommandSpec{
		Plane: PlaneData,
		Resources: resources.ResourceRequirement{
			Project:   resources.Required,
			Workspace: resources.Required,
			Branch:    resources.Optional,
		},
	}
	ApplyCommandSpec(genCmd, genBase.withMutation(MutationReadOnly))
	addSpecCommands(genCmd, []specCommand{
		{genTypesCmd, genBase.withMutation(MutationWriteCapable)},
	})
	keyFlags := genKeysCmd.Flags()
	keyFlags.StringSliceVar(&override, "override-name", []string{}, "Override specific variable names.")
	// BytePlus does not use the deprecated original preview branch key generator:
	// genCmd.AddCommand(genKeysCmd)
	signingKeyFlags := genSigningKeyCmd.Flags()
	signingKeyFlags.Var(&algorithm, "algorithm", "Algorithm for signing key generation.")
	signingKeyFlags.BoolVar(&appendKeys, "append", false, "Append new key to existing keys file instead of overwriting.")
	// Local signing keys are not keys trusted by a remote BytePlus Supabase project:
	// genCmd.AddCommand(genSigningKeyCmd)
	tokenFlags := genJWTCmd.Flags()
	tokenFlags.StringVar(&claims.Role, "role", "", "Postgres role to use.")
	cobra.CheckErr(genJWTCmd.MarkFlagRequired("role"))
	tokenFlags.StringVar(&claims.Subject, "sub", "", "User ID to impersonate.")
	genJWTCmd.Flag("sub").DefValue = "anonymous"
	tokenFlags.TimeVar(&expiry, "exp", time.Time{}, []string{time.RFC3339}, "Expiry timestamp for this token.")
	tokenFlags.DurationVar(&validFor, "valid-for", time.Minute*30, "Validity duration for this token.")
	tokenFlags.StringVar(&payload, "payload", "{}", "Custom claims in JSON format.")
	// Locally signed bearer tokens are not guaranteed to be trusted by a remote project:
	// genCmd.AddCommand(genJWTCmd)
	return genCmd
}

func parseClaims(custom jwt.MapClaims) error {
	// Initialise default claims
	now := time.Now()
	if expiry.IsZero() {
		expiry = now.Add(validFor)
	} else {
		now = expiry.Add(-validFor)
	}
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(expiry)
	// Set is_anonymous = true for authenticated role without explicit user ID
	if strings.EqualFold(claims.Role, "authenticated") && len(claims.Subject) == 0 {
		claims.IsAnon = true
	}
	// Override with custom claims
	if dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		TagName: "json",
		Squash:  true,
		Result:  &custom,
	}); err != nil {
		return errors.Errorf("failed to init decoder: %w", err)
	} else if err := dec.Decode(claims); err != nil {
		return errors.Errorf("failed to decode claims: %w", err)
	}
	if err := json.Unmarshal([]byte(payload), &custom); err != nil {
		return errors.Errorf("failed to parse payload: %w", err)
	}
	return nil
}
