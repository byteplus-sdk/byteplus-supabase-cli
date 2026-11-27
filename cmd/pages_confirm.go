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
	"context"
	"fmt"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"
)

func pagesDeleteTarget(kind, value string, target byteplus.PagesTarget) string {
	return fmt.Sprintf("%s %s in workspace %s, branch %s", kind, value, target.WorkspaceID, target.BranchID)
}

func confirmPagesDelete(cmd *cobra.Command, object string) error {
	if viper.GetBool("YES") {
		return nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return utils.NewValidationError("missing required flag: --yes")
	}
	title := fmt.Sprintf("Do you want to delete Pages %s? This action is irreversible.", utils.Aqua(object))
	confirmed, err := utils.NewConsole().PromptYesNo(cmd.Context(), title, false)
	if err != nil {
		return err
	}
	if !confirmed {
		return errors.New(context.Canceled)
	}
	return nil
}
