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

package pause

import (
	"context"
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/google/uuid"
)

func Run(ctx context.Context, branchId string) error {
	projectRef, err := GetBranchProjectRef(ctx, branchId)
	if err != nil {
		return err
	}
	if resp, err := utils.GetSupabase().V1PauseAProjectWithResponse(ctx, projectRef); err != nil {
		return errors.Errorf("failed to pause branch: %w", err)
	} else if resp.StatusCode() != http.StatusOK {
		return errors.Errorf("unexpected pause branch status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	return nil
}

func GetBranchProjectRef(ctx context.Context, branchId string) (string, error) {
	if utils.ProjectRefPattern.Match([]byte(branchId)) {
		return branchId, nil
	}
	if err := uuid.Validate(branchId); err == nil {
		resp, err := utils.GetSupabase().V1GetABranchConfigWithResponse(ctx, branchId)
		if err != nil {
			return "", errors.Errorf("failed to get branch: %w", err)
		} else if resp.JSON200 == nil {
			return "", errors.Errorf("unexpected get branch status %d: %s", resp.StatusCode(), string(resp.Body))
		}
		return resp.JSON200.Ref, nil
	}
	resp, err := utils.GetSupabase().V1GetABranchWithResponse(ctx, flags.Target.ProjectID, branchId)
	if err != nil {
		return "", errors.Errorf("failed to find branch: %w", err)
	} else if resp.JSON200 == nil {
		return "", errors.Errorf("unexpected find branch status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	return resp.JSON200.ProjectRef, nil
}
