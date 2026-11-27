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
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/secrets/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, projectRef string, args []string, fsys afero.Fs) error {
	if len(args) == 0 {
		secrets, err := list.GetSecretDigests(ctx, projectRef)
		if err != nil {
			return err
		}
		for _, secret := range secrets {
			if !strings.HasPrefix(secret.Name, "SUPABASE_") {
				args = append(args, secret.Name)
			}
		}
	}
	// 1. Sanity checks.
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "You have not set any function secrets, nothing to do.")
		return nil
	}
	msg := fmt.Sprintf("Do you want to unset these function secrets?\n • %s\n\n", strings.Join(args, "\n • "))
	if shouldUnset, err := utils.NewConsole().PromptYesNo(ctx, msg, true); err != nil {
		return err
	} else if !shouldUnset {
		return errors.New(context.Canceled)
	}
	// 2. Unset secret(s).
	resp, err := utils.GetSupabase().V1BulkDeleteSecretsWithResponse(ctx, projectRef, args)
	if err != nil {
		return errors.Errorf("failed to delete secrets: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return errors.New("Unexpected error unsetting project secrets: " + string(resp.Body))
	}
	fmt.Println("Finished " + utils.Aqua("supabase secrets unset") + ".")
	return nil
}
