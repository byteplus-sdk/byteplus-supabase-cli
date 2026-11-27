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

package unset

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/secrets/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

const byteplusSystemSecretHTTPProxyDisableKeepAlive = "FAAS_HTTP_PROXY_DISABLE_KEEPALIVE"

// RunBytePlus deletes user-managed Edge Function secrets through the selected branch gateway.
func RunBytePlus(ctx context.Context, client *byteplus.Client, workspaceID, branchID string, args []string) error {
	if len(args) == 0 {
		secrets, err := list.GetSecretDigestsBytePlus(ctx, client, workspaceID, branchID)
		if err != nil {
			return err
		}
		for _, secret := range secrets {
			if !isBytePlusSystemSecret(secret.Name) {
				args = append(args, secret.Name)
			}
		}
	}
	for _, name := range args {
		if isBytePlusSystemSecret(name) {
			return errors.Errorf("cannot unset system-managed function secret %s", name)
		}
	}
	if len(args) == 0 {
		fmt.Println("You have not set any function secrets, nothing to do.")
		return nil
	}
	msg := fmt.Sprintf("Do you want to unset these function secrets?\n • %s\n\n", strings.Join(args, "\n • "))
	if shouldUnset, err := utils.NewConsole().PromptYesNo(ctx, msg, true); err != nil {
		return err
	} else if !shouldUnset {
		return errors.New(context.Canceled)
	}
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(args)
	if err != nil {
		return errors.Errorf("failed to encode secrets unset request: %w", err)
	}
	if _, err := access.DoRequest(ctx, http.MethodDelete, "/v1/projects/default/secrets", bytes.NewReader(payload)); err != nil {
		return err
	}
	fmt.Println("Finished " + utils.Aqua("supabase secrets unset") + ".")
	return nil
}

func isBytePlusSystemSecret(name string) bool {
	return strings.HasPrefix(name, "SUPABASE_") || name == byteplusSystemSecretHTTPProxyDisableKeepAlive
}
