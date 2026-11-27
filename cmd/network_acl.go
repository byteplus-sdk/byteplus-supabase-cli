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
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	restrictionsmanage "github.com/byteplus-sdk/byteplus-supabase-cli/internal/restrictions/manage"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	networkACLIPList []string
	networkACLMode   string

	networkACLCmd = &cobra.Command{
		Use:   "network-acl",
		Short: "Manage the Supabase workspace IP allow-list",
		Long: `Manage the ByteAIDAP Workspace IP allow-list (Access Control List).

Each workspace has at most one allow-list (name is fixed to "acl-default", type is
"Allow"). An empty IP list means "allow all"; a list containing only 127.0.0.1
means "deny all". Entries accept IPv4 addresses and CIDR blocks (up to 300 per list).

set requires --ip. --mode {cover|append|delete} controls how the supplied IPs
combine with the existing list; note "--mode delete" removes only the supplied
IPs, whereas the "delete" subcommand removes the entire allow-list.`,
		Example: `  # Show the current allow-list
  byteplus-supabase-cli workspaces network-acl get <workspace-id>

  # Replace the list with these IPs (cover is the default mode)
  byteplus-supabase-cli workspaces network-acl set <workspace-id> --ip 10.0.0.1 --ip 192.168.0.0/16

  # Append one IP to the existing list
  byteplus-supabase-cli workspaces network-acl set <workspace-id> --mode append --ip 172.16.0.1

  # Remove one IP from the list (keeps the rest)
  byteplus-supabase-cli workspaces network-acl set <workspace-id> --mode delete --ip 10.0.0.1

  # Allow all / deny all
  byteplus-supabase-cli workspaces network-acl set <workspace-id> --ip 0.0.0.0/0
  byteplus-supabase-cli workspaces network-acl set <workspace-id> --ip 127.0.0.1

  # Remove the entire allow-list
  byteplus-supabase-cli workspaces network-acl delete <workspace-id>`,
	}

	networkACLGetCmd = &cobra.Command{
		Use:   "get [ref/workspace-id]",
		Short: "Show the workspace IP allow-list",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			fsys := afero.NewOsFs()
			if len(args) > 0 {
				flags.Target.WorkspaceID = strings.TrimSpace(args[0])
			}
			if err := loadOrPromptBytePlusProjectRef(ctx, fsys, "Which workspace do you want to view the IP allow-list for?"); err != nil {
				return err
			}
			return restrictionsmanage.Get(ctx, flags.Target.WorkspaceID)
		},
	}

	networkACLSetCmd = &cobra.Command{
		Use:   "set [ref/workspace-id] --ip <ip|cidr>",
		Short: "Create or modify the workspace IP allow-list (requires --ip)",
		Long: `Create or modify the workspace IP allow-list.

--ip is required: supply at least one IP or CIDR. It may be supplied multiple
times or as a comma-separated list. Pass 0.0.0.0/0 to allow all, or 127.0.0.1 to
deny all. --mode selects how the IPs are combined with the existing list:

  --mode cover   (default) replace the list with the supplied IPs
  --mode append  add the supplied IPs to the existing list
  --mode delete  remove the supplied IPs from the existing list

Note: "--mode delete" only removes the supplied IPs from the list; it is not the
"network-acl delete" subcommand, which removes the entire allow-list.

If the workspace has no allow-list yet, "set" creates one using the supplied
IPs (the --mode flag is ignored for the initial create; "--mode delete" is
rejected).`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			fsys := afero.NewOsFs()
			if len(args) > 0 {
				flags.Target.WorkspaceID = strings.TrimSpace(args[0])
			}
			// Validate flags before resolving the workspace so a missing --ip fails
			// fast without a region prompt or a network round-trip.
			ips, err := flattenIPFlags(networkACLIPList)
			if err != nil {
				return err
			}
			mode, err := normalizeACLMode(networkACLMode)
			if err != nil {
				return err
			}
			if err := loadOrPromptBytePlusProjectRef(ctx, fsys, "Which workspace do you want to modify the IP allow-list for?"); err != nil {
				return err
			}
			return restrictionsmanage.Set(ctx, restrictionsmanage.Params{
				WorkspaceID: flags.Target.WorkspaceID,
				IPList:      ips,
				ModifyMode:  mode,
			})
		},
	}

	networkACLDeleteCmd = &cobra.Command{
		Use:   "delete [ref/workspace-id]",
		Short: "Remove the workspace IP allow-list",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			fsys := afero.NewOsFs()
			if len(args) > 0 {
				flags.Target.WorkspaceID = strings.TrimSpace(args[0])
			}
			if err := loadOrPromptBytePlusProjectRef(ctx, fsys, "Which workspace do you want to remove the IP allow-list from?"); err != nil {
				return err
			}
			return restrictionsmanage.Delete(ctx, flags.Target.WorkspaceID)
		},
	}
)

func registerNetworkACLCommands() {
	getFlags := networkACLGetCmd.Flags()
	getFlags.StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(getFlags.Lookup("workspace-id"))

	setFlags := networkACLSetCmd.Flags()
	setFlags.StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(setFlags.Lookup("workspace-id"))
	setFlags.StringSliceVar(&networkACLIPList, "ip", nil, "(required) IP address or CIDR to allow (repeat or comma-separate; up to 300). Pass 0.0.0.0/0 to allow all, or 127.0.0.1 to deny all.")
	setFlags.StringVar(&networkACLMode, "mode", "cover", "Modify mode when the list already exists: cover (default), append, delete.")

	deleteFlags := networkACLDeleteCmd.Flags()
	deleteFlags.StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(deleteFlags.Lookup("workspace-id"))

	networkACLCmd.AddCommand(networkACLGetCmd)
	networkACLCmd.AddCommand(networkACLSetCmd)
	networkACLCmd.AddCommand(networkACLDeleteCmd)
}

// flattenIPFlags normalizes --ip entries. StringSliceVar already splits on ',',
// but callers may pad values with spaces or duplicate them; strip both. Caps at
// 300 to match the ByteAIDAP AccessControlList upper bound.
func flattenIPFlags(raw []string) ([]string, error) {
	seen := map[string]struct{}{}
	var ips []string
	for _, entry := range raw {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		ips = append(ips, trimmed)
	}
	if len(ips) == 0 {
		return nil, errors.New("--ip is required. Supply at least one IP or CIDR; pass 0.0.0.0/0 to allow all, or 127.0.0.1 to deny all.")
	}
	if len(ips) > 300 {
		return nil, errors.New("too many entries: at most 300 IPs or CIDRs per allow-list.")
	}
	return ips, nil
}

// normalizeACLMode maps the user-facing lowercase --mode value onto the
// capitalized ByteAIDAP ModifyMode string the API expects.
func normalizeACLMode(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "cover":
		return byteplus.ACLModifyModeCover, nil
	case "append":
		return byteplus.ACLModifyModeAppend, nil
	case "delete":
		return byteplus.ACLModifyModeDelete, nil
	default:
		return "", errors.New("invalid --mode. Expected cover, append, or delete.")
	}
}
