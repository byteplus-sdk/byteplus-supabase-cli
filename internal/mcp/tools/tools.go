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
	"context"
	"sort"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const serverName = "byteplus-supabase-cli"

func Version() string {
	if utils.Version == "" {
		return "dev"
	}
	return utils.Version
}

// listLimit normalises the count parameter through the shared pagination policy.
func listLimit(count int) int {
	return pagination.NormalizeListLimit(count)
}

// allSpecs is the full tool catalog before policy filtering. New feature groups are
// registered here as thin adapters over fork-specific Run functions and byteplus.Client
// (see database_tools.go).
//
// Policy filtering runs after the complete tool catalog is assembled, so
// disabled tools neither register nor validate as --disabled-tools names.
func allSpecs() []toolSpec {
	var specs []toolSpec
	specs = append(specs, systemTools()...)
	specs = append(specs, databaseTools()...)
	specs = append(specs, accountTools()...)
	specs = append(specs, developmentTools()...)
	specs = append(specs, branchingTools()...)
	specs = append(specs, functionsTools()...)
	specs = append(specs, storageTools()...)
	specs = append(specs, computeTools()...)
	specs = append(specs, authTools()...)
	specs = append(specs, sandboxTools()...)
	specs = append(specs, aiGatewayTools()...)
	specs = append(specs, pagesTools()...)
	specs = append(specs, networkTools()...)
	specs = append(specs, workspaceSettingsTools()...)
	specs = append(specs, secretsTools()...)

	avail := availableFeatures()
	kept := specs[:0]
	for _, t := range specs {
		if t.meta.feature == "" || avail[t.meta.feature] {
			kept = append(kept, t)
		}
	}
	return kept
}

// registerTools registers the allowed tools with the server. All policy filtering
// (feature groups, read-only, workspace binding, denylist) is applied in one place here.
//
// Backward-compatible aliases are collected for every registered tool and installed as a
// single receiving middleware that rewrites old names to their canonical name on
// tools/call (see aliases.go). Disabling the canonical name (above) drops the whole tool
// including its aliases; disabling an alias name removes only that one alias route while
// the canonical tool stays available.
func registerTools(s *mcp.Server, p *policy) {
	aliases := make(map[string]string)
	for _, t := range allSpecs() {
		if !p.allows(t.meta.name, t.meta.feature, t.meta.mutating) {
			continue
		}
		t.register(s, p)
		for _, a := range t.meta.aliases {
			if p.disabledTools[a] {
				continue
			}
			aliases[a] = t.meta.name
		}
	}
	if len(aliases) > 0 {
		s.AddReceivingMiddleware(aliasRewriteMiddleware(aliases))
	}
}

// RegisterTools exposes the shared tool catalog to either MCP transport.
func RegisterTools(s *mcp.Server, opts Options) {
	p := newPolicy(opts)
	registerTools(s, &p)
}

// systemTools are transport-layer tools without a feature group; they are always exposed regardless of the enabled feature set (only the denylist can remove them).
func systemTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "health_check",
			title:       "Health check",
			description: "Return the server identity and active access policy. Use to verify the MCP connection is working.",
		}, healthCheck),
		defineTool(meta{
			name:        "list_regions",
			title:       "List available regions",
			description: "List the BytePlus regions this server can reach, derived from the regions the caller's own workspaces live in. Call this before a regional call when unsure which region to pass.",
		}, listRegions),
	}
}

// healthInput has no parameters.
type healthInput struct{}

func healthCheck(_ context.Context, p *policy, _ healthInput) (string, error) {
	out := map[string]any{
		"server":    serverName,
		"version":   Version(),
		"read_only": p.readOnly,
		"features":  p.enabledFeatures(),
	}
	// The session scope is reported so a caller can confirm which URL parameters
	// actually took effect instead of inferring it from the tool list.
	if p.region != "" {
		out["region"] = p.region
	}
	if p.workspaceRef != "" {
		out["workspace_id"] = p.workspaceRef
	}
	return toJSON(out)
}

// listRegionsInput has no parameters.
type listRegionsInput struct{}

// listRegions derives the reachable regions from the caller's workspaces instead
// of shipping a hard-coded catalog: the backend stays the source of truth, so a
// newly served region shows up without a code change.
//
// It is how a caller discovers which region to pass, so it must work before any
// region is known: the lookup is pinned to the region the session or credentials
// already carry, falling back to the default instead of demanding a region.
func listRegions(ctx context.Context, p *policy, _ listRegionsInput) (string, error) {
	client, err := p.readClientWithoutRegion(ctx)
	if err != nil {
		return "", err
	}
	page, err := client.ListProjects(ctx, listLimit(0), 0)
	if err != nil {
		return "", err
	}
	seen := map[string]struct{}{}
	regions := make([]string, 0, len(page.Projects))
	for _, project := range page.Projects {
		workspaces, callErr := client.ListWorkspaces(ctx, byteplus.ListWorkspacesParams{
			ProjectName: project.ProjectID,
			Limit:       listLimit(0),
		})
		if callErr != nil {
			if byteplus.IsPermissionDenied(callErr) {
				continue
			}
			return "", callErr
		}
		for _, workspace := range workspaces.Workspaces {
			region := strings.TrimSpace(workspace.RegionID)
			if region == "" {
				continue
			}
			if _, ok := seen[region]; ok {
				continue
			}
			seen[region] = struct{}{}
			regions = append(regions, region)
		}
	}
	sort.Strings(regions)
	out := map[string]any{
		"regions": regions,
		"count":   len(regions),
	}
	// The hosted server has no default region, so advertising one would invite a
	// caller to omit the region and then be rejected.
	if !hosted(ctx) {
		out["default"] = byteplus.DefaultRegion
	}
	return toJSON(out)
}
