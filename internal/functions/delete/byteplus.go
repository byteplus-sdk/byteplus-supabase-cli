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

package delete

import (
	"context"
	"fmt"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/gateway"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

// RunBytePlus deletes an Edge Function through the selected branch gateway.
func RunBytePlus(ctx context.Context, client *byteplus.Client, target resources.ResourceContext, slug string) error {
	if err := utils.ValidateFunctionSlug(slug); err != nil {
		return err
	}
	access, err := client.ResolvePgMetaAccess(ctx, target.WorkspaceID, target.BranchID)
	if err != nil {
		return err
	}
	if err := gateway.Delete(ctx, access, slug); err != nil {
		if gateway.IsNotFound(err) {
			return errors.Errorf("Function %s does not exist on the Supabase project: %w", slug, ErrNoDelete)
		}
		return err
	}
	fmt.Printf("Deleted Function %s from project %s.\n", utils.Aqua(slug), utils.Aqua(target.WorkspaceID))
	return nil
}
