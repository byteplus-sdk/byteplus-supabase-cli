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
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/cobra"
)

func newConfigureCmd(RuntimeContext) *cobra.Command {
	command := &cobra.Command{
		Use:   "configure",
		Short: "Manage BytePlus credential profiles",
		Args:  cobra.NoArgs,
	}
	set := newConfigureSetCmd()
	get := newConfigureGetCmd()
	list := newConfigureListCmd()
	del := newConfigureDeleteCmd()
	ApplyCommandSpec(set, CommandSpec{Plane: PlaneLocal, Mutation: MutationWriteCapable})
	ApplyCommandSpec(get, CommandSpec{Plane: PlaneLocal, Mutation: MutationReadOnly})
	ApplyCommandSpec(list, CommandSpec{Plane: PlaneLocal, Mutation: MutationReadOnly})
	ApplyCommandSpec(del, CommandSpec{Plane: PlaneLocal, Mutation: MutationDestructive, RequiresConfirmation: true})
	command.AddCommand(del, get, list, set)
	return command
}

func newConfigureSetCmd() *cobra.Command {
	var profileName, accessKey, secretKey, sessionToken, region, endpoint, iamEndpoint string
	command := &cobra.Command{
		Use:   "set",
		Short: "Set BytePlus AK/SK profile configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			profileName = strings.TrimSpace(profileName)
			accessKey = strings.TrimSpace(accessKey)
			secretKey = strings.TrimSpace(secretKey)
			sessionToken = strings.TrimSpace(sessionToken)
			region = strings.TrimSpace(region)
			endpoint = strings.TrimSpace(endpoint)
			iamEndpoint = strings.TrimSpace(iamEndpoint)
			if profileName == "" {
				profileName = "default"
			}
			if accessKey == "" {
				return fmt.Errorf("--access-key is required")
			}
			if secretKey == "" {
				return fmt.Errorf("--secret-key is required")
			}
			if region == "" {
				return fmt.Errorf("--region is required")
			}
			if endpoint == "" {
				if err := byteplus.ValidateRegion(region); err != nil {
					return err
				}
			}

			cfg, err := byteplus.LoadFileConfig()
			if err != nil {
				return err
			}
			cfg.Profiles[profileName] = &byteplus.Profile{
				Name:         profileName,
				Mode:         byteplus.ModeAK,
				AccessKey:    accessKey,
				SecretKey:    secretKey,
				SessionToken: sessionToken,
				Region:       region,
				Endpoint:     endpoint,
				IAMEndpoint:  iamEndpoint,
			}
			cfg.Current = profileName
			if err := byteplus.SaveFileConfig(cfg); err != nil {
				return err
			}
			path, err := byteplus.ConfigFilePath()
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Saved BytePlus profile %q to %s.\n", profileName, path)
			return nil
		},
	}
	command.Flags().StringVar(&profileName, "profile", "default", "Credential profile name")
	command.Flags().StringVar(&accessKey, "access-key", "", "BytePlus Access Key ID")
	command.Flags().StringVar(&secretKey, "secret-key", "", "BytePlus Secret Access Key")
	command.Flags().StringVar(&sessionToken, "session-token", "", "STS session token (optional)")
	command.Flags().StringVar(&region, "region", "", "BytePlus region")
	command.Flags().StringVar(&endpoint, "endpoint", "", "Test-only BytePlus AIDAP endpoint override")
	command.Flags().StringVar(&iamEndpoint, "iam-endpoint", "", "Test-only BytePlus IAM endpoint override")
	_ = command.Flags().MarkHidden("endpoint")
	_ = command.Flags().MarkHidden("iam-endpoint")
	return command
}

type configureProfileOutput struct {
	Profile   string `json:"profile"`
	Current   bool   `json:"current"`
	Mode      string `json:"mode"`
	AccessKey string `json:"access_key,omitempty"`
	Region    string `json:"region,omitempty"`
}

func newConfigureGetCmd() *cobra.Command {
	var profileName string
	command := &cobra.Command{
		Use:   "get",
		Short: "Show BytePlus profile configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := byteplus.LoadFileConfig()
			if err != nil {
				return err
			}
			name := strings.TrimSpace(profileName)
			if name == "" {
				name = strings.TrimSpace(cfg.Current)
			}
			if name == "" {
				name = "default"
			}
			profile := cfg.Profiles[name]
			if profile == nil {
				return fmt.Errorf("BytePlus profile %q not found", name)
			}
			output := newConfigureProfileOutput(profile, name, name == cfg.Current)
			return writeConfigureProfile(cmd, output)
		},
	}
	command.Flags().StringVar(&profileName, "profile", "", "Profile name (defaults to the current profile)")
	return command
}

func newConfigureListCmd() *cobra.Command {
	var limit, offset int
	command := &cobra.Command{
		Use:   "list",
		Short: "List BytePlus profiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			limit = normalizeBytePlusPageLimit(limit)
			cfg, err := byteplus.LoadFileConfig()
			if err != nil {
				return err
			}
			names := make([]string, 0, len(cfg.Profiles))
			for name := range cfg.Profiles {
				names = append(names, name)
			}
			sort.Strings(names)
			total := len(names)
			names = pagination.Slice(names, offset, limit)
			output := make([]configureProfileOutput, 0, len(names))
			for _, name := range names {
				profile := cfg.Profiles[name]
				if profile == nil {
					continue
				}
				output = append(output, newConfigureProfileOutput(profile, name, name == cfg.Current))
			}
			return writeConfigureProfiles(cmd, output, offset, total, limit)
		},
	}
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of profiles to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of profiles to skip.")
	return command
}

func newConfigureDeleteCmd() *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:     "delete <profile>",
		Aliases: []string{"rm"},
		Short:   "Delete a BytePlus profile",
		Long: `Delete one named profile from the local BytePlus configuration file.

The profile must be named positionally and --yes is required, so this command
can never silently delete whichever profile happens to be current. Deleting the
current profile selects the first remaining profile alphabetically, or resets
the current profile to "default" when none remain.`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("profile is required; use `%s <profile> --yes`", cmd.CommandPath())
			}
			if len(args) > 1 {
				return fmt.Errorf("delete accepts exactly one profile; use `%s <profile> --yes`", cmd.CommandPath())
			}
			if strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("profile cannot be empty; use `%s <profile> --yes`", cmd.CommandPath())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			profileName := strings.TrimSpace(args[0])
			if !yes {
				return fmt.Errorf("refusing to delete BytePlus profile %q without confirmation; rerun with --yes", profileName)
			}

			cfg, err := byteplus.LoadFileConfig()
			if err != nil {
				return err
			}
			if cfg.Profiles[profileName] == nil {
				return fmt.Errorf("BytePlus profile %q not found", profileName)
			}

			delete(cfg.Profiles, profileName)
			if cfg.Current == profileName {
				cfg.Current = "default"
				names := make([]string, 0, len(cfg.Profiles))
				for name := range cfg.Profiles {
					names = append(names, name)
				}
				sort.Strings(names)
				if len(names) > 0 {
					cfg.Current = names[0]
				}
			}
			if err := byteplus.SaveFileConfig(cfg); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted BytePlus profile %q.\n", profileName)
			return nil
		},
	}
	command.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm profile deletion")
	return command
}

func newConfigureProfileOutput(profile *byteplus.Profile, name string, current bool) configureProfileOutput {
	return configureProfileOutput{
		Profile:   name,
		Current:   current,
		Mode:      profile.Mode,
		AccessKey: maskConfigureAccessKey(profile.AccessKey),
		Region:    profile.Region,
	}
}

func writeConfigureProfile(cmd *cobra.Command, output configureProfileOutput) error {
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), output)
	}
	writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	fmt.Fprintf(writer, "Profile:\t%s\n", output.Profile)
	fmt.Fprintf(writer, "Current:\t%t\n", output.Current)
	fmt.Fprintf(writer, "Mode:\t%s\n", output.Mode)
	fmt.Fprintf(writer, "Access Key:\t%s\n", output.AccessKey)
	fmt.Fprintf(writer, "Region:\t%s\n", output.Region)
	return writer.Flush()
}

func writeConfigureProfiles(cmd *cobra.Command, output []configureProfileOutput, offset, total, limit int) error {
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
			pagination.NewListOutput(output, offset, len(output), total, limit))
	}
	writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "CURRENT\tPROFILE\tMODE\tACCESS KEY\tREGION")
	for _, profile := range output {
		current := ""
		if profile.Current {
			current = "*"
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n",
			current,
			profile.Profile,
			profile.Mode,
			profile.AccessKey,
			profile.Region,
		)
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	pagination.FprintFooter(cmd.ErrOrStderr(), "profiles", "", offset, len(output), total, limit)
	return nil
}

func maskConfigureAccessKey(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) <= 8 {
		return strings.Repeat("*", len(value))
	}
	return value[:4] + strings.Repeat("*", len(value)-8) + value[len(value)-4:]
}
