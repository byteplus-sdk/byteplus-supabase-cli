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

package get

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/sso/internal/render"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/google/uuid"
)

func Run(ctx context.Context, ref, providerId, format string) error {
	parsed, err := uuid.Parse(providerId)
	if err != nil {
		return errors.Errorf("failed to parse provider id: %w", err)
	}
	resp, err := utils.GetSupabase().V1GetASsoProviderWithResponse(ctx, ref, parsed)
	if err != nil {
		return err
	}

	if resp.JSON200 == nil {
		if resp.StatusCode() == http.StatusNotFound {
			return errors.Errorf("An identity provider with ID %q could not be found.", providerId)
		}

		return errors.New("Unexpected error fetching identity provider: " + string(resp.Body))
	}

	switch format {
	case utils.OutputMetadata:
		_, err := fmt.Println(*resp.JSON200.Saml.MetadataXml)
		return err
	case utils.OutputPretty:
		return render.SingleMarkdown(*resp.JSON200)
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	default:
		return utils.EncodeOutput(format, os.Stdout, resp.JSON200)
	}
}
