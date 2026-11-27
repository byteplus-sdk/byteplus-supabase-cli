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

package byteplus

import (
	"context"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/go-errors/errors"
)

type DescribeComputesResult struct {
	Total    int
	Computes []Compute
}

type Compute struct {
	WorkspaceID           string  `json:"WorkspaceId"`
	BranchID              string  `json:"BranchId"`
	ComputeID             string  `json:"ComputeId"`
	ComputeName           string  `json:"ComputeName"`
	ComputeStatus         string  `json:"ComputeStatus"`
	ComputeRole           string  `json:"ComputeRole"`
	ServiceType           string  `json:"ServiceType"`
	AutoScalingLimitMinCU float64 `json:"AutoScalingLimitMinCU"`
	AutoScalingLimitMaxCU float64 `json:"AutoScalingLimitMaxCU"`
	EnableAnalytics       string  `json:"EnableAnalytics"`
	CreationSource        string  `json:"CreationSource"`
	Disabled              bool    `json:"Disabled"`
	CreateTime            string  `json:"CreateTime"`
	UpdateTime            string  `json:"UpdateTime"`
	LastActiveTime        string  `json:"LastActiveTime"`
	StatusChangedTime     string  `json:"StatusChangedTime"`
	SuspendedTime         string  `json:"SuspendedTime"`
}

type CreateComputeParams struct {
	WorkspaceID           string
	BranchID              string
	ComputeName           string
	ComputeRole           string
	AutoScalingLimitMinCU float64
	AutoScalingLimitMaxCU float64
}

type ModifyComputeSpecParams struct {
	WorkspaceID           string
	ComputeID             string
	AutoScalingLimitMinCU float64
	AutoScalingLimitMaxCU float64
}

type ModifyComputeNameParams struct {
	WorkspaceID string
	ComputeID   string
	ComputeName string
}

func (c *Client) CreateCompute(ctx context.Context, params CreateComputeParams) (Compute, error) {
	settings := (&aidap.ComputeSettingsForCreateComputeInput{}).
		SetComputeRole(params.ComputeRole).
		SetAutoScalingLimitMinCU(params.AutoScalingLimitMinCU).
		SetAutoScalingLimitMaxCU(params.AutoScalingLimitMaxCU)
	input := (&aidap.CreateComputeInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID).
		SetComputeSettings(settings)
	if params.ComputeName != "" {
		input.SetComputeName(params.ComputeName)
	}
	resp, err := c.aidap.CreateComputeWithContext(ctx, input)
	if err != nil {
		return Compute{}, errors.Errorf("failed to create compute: %w", err)
	}
	var out struct {
		Compute Compute `json:"Compute"`
	}
	if err := remarshal(resp, &out); err != nil {
		return Compute{}, err
	}
	return out.Compute, nil
}

func (c *Client) DescribeComputes(ctx context.Context, workspaceID, branchID, serviceType string) (DescribeComputesResult, error) {
	input := (&aidap.DescribeComputesInput{}).
		SetWorkspaceId(workspaceID).
		SetBranchId(branchID)
	if serviceType != "" {
		input.SetServiceType(serviceType)
	}
	resp, err := c.aidap.DescribeComputesWithContext(ctx, input)
	if err != nil {
		return DescribeComputesResult{}, errors.Errorf("failed to describe computes: %w", err)
	}
	var result DescribeComputesResult
	if err := remarshal(resp, &result); err != nil {
		return DescribeComputesResult{}, err
	}
	return result, nil
}

func (c *Client) DescribeBranchComputes(ctx context.Context, workspaceID, branchID, serviceType string) (DescribeComputesResult, error) {
	serviceTypes := []string{strings.TrimSpace(serviceType)}
	if serviceTypes[0] == "" {
		serviceTypes = []string{ServiceTypeDatabase, ServiceTypeSupabase}
	}
	var merged DescribeComputesResult
	seen := map[string]struct{}{}
	for _, serviceType := range serviceTypes {
		result, err := c.DescribeComputes(ctx, workspaceID, branchID, serviceType)
		if err != nil {
			return DescribeComputesResult{}, err
		}
		for _, compute := range result.Computes {
			if compute.ComputeID == "" {
				continue
			}
			if _, ok := seen[compute.ComputeID]; ok {
				continue
			}
			seen[compute.ComputeID] = struct{}{}
			merged.Computes = append(merged.Computes, compute)
		}
	}
	merged.Total = len(merged.Computes)
	return merged, nil
}

func (c *Client) DescribeBranchCompute(ctx context.Context, workspaceID, branchID, computeID string) (Compute, error) {
	computeID = strings.TrimSpace(computeID)
	if computeID == "" {
		return Compute{}, errors.New("compute id is required")
	}
	result, err := c.DescribeBranchComputes(ctx, workspaceID, branchID, "")
	if err != nil {
		return Compute{}, err
	}
	for _, compute := range result.Computes {
		if compute.ComputeID == computeID {
			return compute, nil
		}
	}
	return Compute{}, errors.Errorf("compute %s not found in branch %s", computeID, branchID)
}

func (c *Client) ModifyComputeSpec(ctx context.Context, params ModifyComputeSpecParams) (Compute, error) {
	resp, err := c.aidap.ModifyComputeSpecWithContext(ctx, (&aidap.ModifyComputeSpecInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetComputeId(params.ComputeID).
		SetAutoScalingLimitMinCU(params.AutoScalingLimitMinCU).
		SetAutoScalingLimitMaxCU(params.AutoScalingLimitMaxCU))
	if err != nil {
		return Compute{}, errors.Errorf("failed to modify compute spec: %w", err)
	}
	var out struct {
		Compute Compute `json:"Compute"`
	}
	if err := remarshal(resp, &out); err != nil {
		return Compute{}, err
	}
	return out.Compute, nil
}

func (c *Client) ModifyComputeName(ctx context.Context, params ModifyComputeNameParams) error {
	_, err := c.aidap.ModifyComputeNameWithContext(ctx, (&aidap.ModifyComputeNameInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetComputeId(params.ComputeID).
		SetComputeName(params.ComputeName))
	return err
}
