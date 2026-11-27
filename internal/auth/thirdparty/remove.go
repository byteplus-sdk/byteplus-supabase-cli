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

package thirdparty

import (
	"context"
	"fmt"
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
)

// RemoveProvider deletes a Third-Party Auth provider by ID. Data-layer helper shared by
// the CLI (RunBytePlusRemove) and the MCP server.
func RemoveProvider(ctx context.Context, client *byteplus.Client, workspaceID, branchID, providerID string) error {
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return err
	}
	if _, err := access.DoRequest(ctx, http.MethodDelete, "/auth/v1/config/third-party-auth/"+providerID, nil); err != nil {
		return err
	}
	return nil
}

func RunBytePlusRemove(ctx context.Context, client *byteplus.Client, workspaceID, branchID, providerID string) error {
	if err := RemoveProvider(ctx, client, workspaceID, branchID, providerID); err != nil {
		return err
	}
	fmt.Printf("Successfully removed third-party auth provider: %s\n", providerID)
	return nil
}
