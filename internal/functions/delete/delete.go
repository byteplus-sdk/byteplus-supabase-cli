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
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, slug string, projectRef string, fsys afero.Fs) error {
	if err := utils.ValidateFunctionSlug(slug); err != nil {
		return err
	}
	if err := Undeploy(ctx, projectRef, slug); err != nil {
		return err
	}
	fmt.Printf("Deleted Function %s from project %s.\n", utils.Aqua(slug), utils.Aqua(projectRef))
	return nil
}

var ErrNoDelete = errors.New("nothing to delete")

func Undeploy(ctx context.Context, projectRef string, slug string) error {
	resp, err := utils.GetSupabase().V1DeleteAFunctionWithResponse(ctx, projectRef, slug)
	if err != nil {
		return errors.Errorf("failed to delete function: %w", err)
	}
	switch resp.StatusCode() {
	case http.StatusNotFound:
		return errors.Errorf("Function %s does not exist on the Supabase project: %w", slug, ErrNoDelete)
	case http.StatusOK:
		return nil
	default:
		return errors.Errorf("unexpected delete function status %d: %s", resp.StatusCode(), string(resp.Body))
	}
}
