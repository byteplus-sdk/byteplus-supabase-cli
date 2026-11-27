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

package download

import (
	"context"
	"fmt"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/google/uuid"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, snippetId string, fsys afero.Fs) error {
	// Convert string to UUID
	id, err := uuid.Parse(snippetId)
	if err != nil {
		return fmt.Errorf("invalid snippet ID: %w", err)
	}
	resp, err := utils.GetSupabase().V1GetASnippetWithResponse(ctx, id)
	if err != nil {
		return errors.Errorf("failed to download snippet: %w", err)
	} else if resp.JSON200 == nil {
		return errors.Errorf("unexpected download snippet status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	fmt.Println(resp.JSON200.Content.Sql)
	return nil
}
