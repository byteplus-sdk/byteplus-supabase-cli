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

package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
)

type ResourceContext struct {
	ProjectID   string
	WorkspaceID string
	BranchID    string
	ComputeID   string
}

type Requirement string

const (
	Required Requirement = "required"
	Optional Requirement = "optional"
	None     Requirement = "none"
)

type ResourceRequirement struct {
	Project   Requirement
	Workspace Requirement
	Branch    Requirement
	Compute   Requirement
}

func (r ResourceContext) Validate(requirement ResourceRequirement) error {
	values := []struct {
		name        string
		value       string
		requirement Requirement
	}{
		{"project", r.ProjectID, requirement.Project},
		{"workspace", r.WorkspaceID, requirement.Workspace},
		{"branch", r.BranchID, requirement.Branch},
		{"compute", r.ComputeID, requirement.Compute},
	}
	for _, item := range values {
		if item.requirement == Required && strings.TrimSpace(item.value) == "" {
			return fmt.Errorf("missing required resource: %s_id", item.name)
		}
	}
	return nil
}

type Resolver struct {
	Client *byteplus.Client
}

func (r Resolver) Resolve(ctx context.Context, input ResourceContext, requirement ResourceRequirement) (ResourceContext, error) {
	if err := input.Validate(requirement); err != nil {
		return ResourceContext{}, err
	}
	if strings.TrimSpace(input.WorkspaceID) == "" {
		return input, nil
	}
	if err := r.resolveBranch(ctx, &input, requirement.Branch); err != nil {
		return ResourceContext{}, err
	}
	if err := r.resolveCompute(ctx, &input, requirement.Compute); err != nil {
		return ResourceContext{}, err
	}
	return input, nil
}

func (r Resolver) resolveBranch(ctx context.Context, input *ResourceContext, requirement Requirement) error {
	if strings.TrimSpace(input.BranchID) != "" || requirement == None {
		return nil
	}
	result, err := r.Client.DescribeDefaultBranch(ctx, input.WorkspaceID)
	if err != nil {
		return fmt.Errorf("resolve default branch for workspace %s: %w", input.WorkspaceID, err)
	}
	input.BranchID = strings.TrimSpace(result.Branch.BranchID)
	if input.BranchID == "" && requirement == Required {
		return fmt.Errorf("workspace %s has no default branch", input.WorkspaceID)
	}
	return nil
}

func (r Resolver) resolveCompute(ctx context.Context, input *ResourceContext, requirement Requirement) error {
	if strings.TrimSpace(input.ComputeID) != "" || requirement == None || strings.TrimSpace(input.BranchID) == "" {
		return nil
	}
	_, computeID, err := r.Client.ResolvePrimaryDatabaseComputeID(ctx, input.WorkspaceID, input.BranchID)
	if err != nil {
		return fmt.Errorf("resolve primary compute for workspace %s branch %s: %w", input.WorkspaceID, input.BranchID, err)
	}
	input.ComputeID = strings.TrimSpace(computeID)
	if input.ComputeID == "" && requirement == Required {
		return fmt.Errorf("workspace %s branch %s has no primary compute", input.WorkspaceID, input.BranchID)
	}
	return nil
}
