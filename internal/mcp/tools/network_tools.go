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
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/go-errors/errors"
)

// defaultACLName is the single workspace IP allow-list the CLI manages.
const defaultACLName = "acl-default"

// networkTools registers the network group: the workspace IP allow-list, the
// endpoint public addresses, and the VPC/subnet/EIP lookups those need.
func networkTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "get_network_restrictions",
			title:       "Get network restrictions",
			feature:     featureAccount,
			description: "Show the workspace IP allow-list (network restrictions). Returns an empty list when no allow-list exists yet.",
		}, getNetworkRestrictions),
		defineTool(meta{
			name:        "create_network_restrictions",
			title:       "Create network restrictions",
			feature:     featureAccount,
			mutating:    true,
			description: "Create the workspace IP allow-list. Fails when one already exists; use update_network_restrictions for that.",
		}, createNetworkRestrictions),
		defineTool(meta{
			name:        "update_network_restrictions",
			title:       "Update network restrictions",
			feature:     featureAccount,
			mutating:    true,
			description: "Update the workspace IP allow-list using cover (replace), append, or delete mode.",
		}, updateNetworkRestrictions),
		defineTool(meta{
			name:        "delete_network_restrictions",
			title:       "Delete network restrictions",
			feature:     featureAccount,
			mutating:    true,
			description: "Delete the workspace IP allow-list, which removes all IP restrictions.",
		}, deleteNetworkRestrictions),
		defineTool(meta{
			name:        "list_endpoints",
			title:       "List endpoints",
			feature:     featureAccount,
			description: "List the network endpoints of a workspace branch and their connection addresses.",
		}, listEndpoints),
		defineTool(meta{
			name:        "enable_public_endpoint",
			title:       "Enable public endpoint",
			feature:     featureAccount,
			mutating:    true,
			description: "Expose a workspace endpoint on the public network. Omit endpoint_id for the shared endpoint, or pass endpoint_id plus an optional eip_id for a dedicated one.",
		}, enablePublicEndpoint),
		defineTool(meta{
			name:        "disable_public_endpoint",
			title:       "Disable public endpoint",
			feature:     featureAccount,
			mutating:    true,
			description: "Remove a workspace endpoint's public address.",
		}, disablePublicEndpoint),
		defineTool(meta{
			name:        "enable_private_endpoint",
			title:       "Enable private endpoint",
			aliases:     []string{"update_workspace_network"},
			feature:     featureAccount,
			mutating:    true,
			description: "Attach a branch to a VPC subnet so the endpoint is reachable privately. internet_protocol is IPv4 (default) or DualStack.",
		}, enablePrivateEndpoint),
		defineTool(meta{
			name:        "list_vpcs",
			title:       "List VPCs",
			feature:     featureAccount,
			description: "List the VPCs visible in the region, for choosing a target for enable_private_endpoint.",
		}, listVpcs),
		defineTool(meta{
			name:        "list_subnets",
			title:       "List subnets",
			feature:     featureAccount,
			description: "List the subnets of one VPC, for choosing a target for enable_private_endpoint.",
		}, listSubnets),
		defineTool(meta{
			name:        "list_eips",
			title:       "List elastic IPs",
			feature:     featureAccount,
			description: "List the elastic IPs visible in the region, for attaching one with enable_public_endpoint.",
		}, listEips),
	}
}

type networkRestrictionsInput struct {
	WorkspaceID string   `json:"workspace_id" jsonschema:"workspace (project) id"`
	IPList      []string `json:"ip_list,omitempty" jsonschema:"IP addresses or CIDRs for the allow-list"`
	ModifyMode  string   `json:"modify_mode,omitempty" jsonschema:"how to apply ip_list: cover (replace), append, or delete; defaults to cover"`
}

func normalizeIPList(values []string) ([]string, error) {
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	if len(out) == 0 {
		return nil, errors.New("ip_list is required and must contain at least one IP address or CIDR")
	}
	return out, nil
}

func normalizeACLMode(mode string) (string, error) {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return byteplus.ACLModifyModeCover, nil
	}
	switch mode {
	case byteplus.ACLModifyModeCover, byteplus.ACLModifyModeAppend, byteplus.ACLModifyModeDelete:
		return mode, nil
	default:
		return "", errors.New("invalid modify_mode: expected cover, append, or delete")
	}
}

func getNetworkRestrictions(ctx context.Context, p *policy, in networkRestrictionsInput) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	result, err := client.DescribeAccessControlList(ctx, workspaceID, defaultACLName)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id":         workspaceID,
		"name":                 defaultACLName,
		"access_control_lists": result.AccessControlLists,
		"total":                result.Total,
	})
}

func createNetworkRestrictions(ctx context.Context, p *policy, in networkRestrictionsInput) (string, error) {
	ips, err := normalizeIPList(in.IPList)
	if err != nil {
		return "", err
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.CreateAccessControlList(ctx, byteplus.AccessControlListParams{
		WorkspaceID: workspaceID, Name: defaultACLName, AclType: byteplus.ACLTypeAllow, IPList: ips,
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"name":         defaultACLName,
		"ip_list":      ips,
	})
}

func updateNetworkRestrictions(ctx context.Context, p *policy, in networkRestrictionsInput) (string, error) {
	ips, err := normalizeIPList(in.IPList)
	if err != nil {
		return "", err
	}
	mode, err := normalizeACLMode(in.ModifyMode)
	if err != nil {
		return "", err
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.ModifyAccessControlList(ctx, byteplus.ModifyAccessControlListParams{
		WorkspaceID: workspaceID, Name: defaultACLName, ModifyMode: mode, IPList: ips,
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"name":         defaultACLName,
		"modify_mode":  mode,
		"ip_list":      ips,
	})
}

func deleteNetworkRestrictions(ctx context.Context, p *policy, in networkRestrictionsInput) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.DeleteAccessControlList(ctx, workspaceID, defaultACLName); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"name":         defaultACLName,
	})
}

type endpointTarget struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

type listEndpointsInput struct {
	endpointTarget
	ComputeID string `json:"compute_id,omitempty" jsonschema:"optional compute id to narrow the endpoints to one compute"`
}

func listEndpoints(ctx context.Context, p *policy, in listEndpointsInput) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	result, err := client.DescribeWorkspaceEndpoints(ctx, byteplus.DescribeWorkspaceEndpointsParams{
		WorkspaceID: workspaceID, BranchID: branchID, ComputeID: strings.TrimSpace(in.ComputeID),
	})
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"endpoints":    result.Endpoints,
		"count":        len(result.Endpoints),
	})
}

type publicEndpointInput struct {
	endpointTarget
	EndpointID string `json:"endpoint_id,omitempty" jsonschema:"endpoint id; omit for the workspace's shared endpoint"`
	EIPID      string `json:"eip_id,omitempty" jsonschema:"elastic IP allocation id; only valid together with endpoint_id"`
}

func resolveEndpointTarget(ctx context.Context, p *policy, in endpointTarget) (*byteplus.Client, string, string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return nil, "", "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return nil, "", "", err
	}
	return client, workspaceID, branchID, nil
}

func enablePublicEndpoint(ctx context.Context, p *policy, in publicEndpointInput) (string, error) {
	endpointID := strings.TrimSpace(in.EndpointID)
	eipID := strings.TrimSpace(in.EIPID)
	if eipID != "" && endpointID == "" {
		return "", errors.New("eip_id requires endpoint_id")
	}
	client, workspaceID, branchID, err := resolveEndpointTarget(ctx, p, in.endpointTarget)
	if err != nil {
		return "", err
	}
	if err := client.CreateEndpointPublicAddress(ctx, byteplus.EndpointPublicAddressParams{
		WorkspaceID: workspaceID, BranchID: branchID, EndpointID: endpointID, EIPID: eipID,
	}); err != nil {
		return "", err
	}
	mode := "shared"
	if endpointID != "" {
		mode = "dedicated"
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"endpoint_id":  endpointID,
		"eip_id":       eipID,
		"mode":         mode,
	})
}

func disablePublicEndpoint(ctx context.Context, p *policy, in publicEndpointInput) (string, error) {
	client, workspaceID, branchID, err := resolveEndpointTarget(ctx, p, in.endpointTarget)
	if err != nil {
		return "", err
	}
	if err := client.DeleteEndpointPublicAddress(ctx, byteplus.EndpointPublicAddressParams{
		WorkspaceID: workspaceID, BranchID: branchID, EndpointID: strings.TrimSpace(in.EndpointID),
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"endpoint_id":  strings.TrimSpace(in.EndpointID),
	})
}

type privateEndpointInput struct {
	endpointTarget
	VPCID            string `json:"vpc_id" jsonschema:"VPC id to attach the branch to"`
	SubnetID         string `json:"subnet_id" jsonschema:"subnet id inside the VPC"`
	InternetProtocol string `json:"internet_protocol,omitempty" jsonschema:"IPv4 (default) or DualStack"`
}

func enablePrivateEndpoint(ctx context.Context, p *policy, in privateEndpointInput) (string, error) {
	vpcID := strings.TrimSpace(in.VPCID)
	subnetID := strings.TrimSpace(in.SubnetID)
	if vpcID == "" || subnetID == "" {
		return "", errors.New("vpc_id and subnet_id are required")
	}
	protocol := strings.TrimSpace(in.InternetProtocol)
	if protocol == "" {
		protocol = "IPv4"
	}
	if protocol != "IPv4" && protocol != "DualStack" {
		return "", errors.New("internet_protocol must be IPv4 or DualStack")
	}
	client, workspaceID, branchID, err := resolveEndpointTarget(ctx, p, in.endpointTarget)
	if err != nil {
		return "", err
	}
	if err := client.ModifyVpcSettings(ctx, byteplus.ModifyVpcSettingsParams{
		WorkspaceID: workspaceID, BranchID: branchID, VpcID: vpcID, SubnetID: subnetID, InternetProtocol: protocol,
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":           true,
		"workspace_id":      workspaceID,
		"branch_id":         branchID,
		"vpc_id":            vpcID,
		"subnet_id":         subnetID,
		"internet_protocol": protocol,
	})
}

type regionalListInput struct {
	Count  int    `json:"count,omitempty" jsonschema:"maximum number of resources to return per page; defaults to 10"`
	Offset int    `json:"offset,omitempty" jsonschema:"pagination offset (number of resources to skip); defaults to 0"`
	Region string `json:"region,omitempty"`
}

func listVpcs(ctx context.Context, p *policy, in regionalListInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	result, err := client.ListVpcs(ctx, limit, in.Offset)
	if err != nil {
		return "", err
	}
	return toJSON(pagination.NewListOutput(result.Vpcs, in.Offset, len(result.Vpcs), result.Total, limit))
}

type listSubnetsInput struct {
	VPCID  string `json:"vpc_id" jsonschema:"VPC id whose subnets should be listed"`
	Count  int    `json:"count,omitempty" jsonschema:"maximum number of subnets to return per page; defaults to 10"`
	Offset int    `json:"offset,omitempty" jsonschema:"pagination offset (number of subnets to skip); defaults to 0"`
	Region string `json:"region,omitempty"`
}

func listSubnets(ctx context.Context, p *policy, in listSubnetsInput) (string, error) {
	vpcID := strings.TrimSpace(in.VPCID)
	if vpcID == "" {
		return "", errors.New("vpc_id is required")
	}
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	result, err := client.ListSubnets(ctx, vpcID, limit, in.Offset)
	if err != nil {
		return "", err
	}
	return toJSON(pagination.NewListOutput(result.Subnets, in.Offset, len(result.Subnets), result.Total, limit))
}

func listEips(ctx context.Context, p *policy, in regionalListInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	result, err := client.ListEips(ctx, limit, in.Offset)
	if err != nil {
		return "", err
	}
	return toJSON(pagination.NewListOutput(result.Eips, in.Offset, len(result.Eips), result.Total, limit))
}
