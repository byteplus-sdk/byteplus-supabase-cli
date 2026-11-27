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

package types

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type BytePlusParams struct {
	WorkspaceID        string
	BranchID           string
	Lang               string
	Schemas            []string
	PostgrestV9Compat  bool
	SwiftAccessControl string
}

func RunBytePlus(ctx context.Context, client *byteplus.Client, params BytePlusParams, w io.Writer) error {
	access, err := client.ResolveSupabasePgMetaAccess(ctx, params.WorkspaceID, params.BranchID, "gen types")
	if err != nil {
		return err
	}
	generatorURL, err := byteplus.BuildPgMetaURL(access.BaseURL, "/postgres/generators/"+params.Lang)
	if err != nil {
		return err
	}
	return runBytePlusHTTPTypes(ctx, access, generatorURL, params, w)
}

func runBytePlusHTTPTypes(ctx context.Context, access byteplus.PgMetaAccess, generatorURL string, params BytePlusParams, w io.Writer) error {
	parsed, err := url.Parse(generatorURL)
	if err != nil {
		return errors.Errorf("failed to parse types generator URL: %w", err)
	}
	schemas := params.Schemas
	if len(schemas) == 0 {
		schemas = utils.RemoveDuplicates(append([]string{"public"}, utils.Config.Api.Schemas...))
	}
	values := parsed.Query()
	values.Set("included_schemas", strings.Join(schemas, ","))
	switch params.Lang {
	case LangTypescript:
		values.Set("detect_one_to_one_relationships", fmt.Sprintf("%t", !params.PostgrestV9Compat))
	case LangSwift:
		values.Set("access_control", params.SwiftAccessControl)
	}
	parsed.RawQuery = values.Encode()
	body, err := access.DoRequestRaw(ctx, http.MethodGet, parsed.String(), nil, byteplus.WithTimeout(byteplus.DBRequestTimeout))
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return errors.Errorf("failed to print generated types: %w", err)
	}
	fmt.Fprintln(w)
	return nil
}
