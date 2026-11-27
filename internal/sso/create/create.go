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

package create

import (
	"context"
	"net/http"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/sso/internal/render"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/sso/internal/saml"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/telemetry"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

var Fs = afero.NewOsFs()

type RunParams struct {
	ProjectRef string
	Format     string

	Type              string
	Domains           []string
	MetadataFile      string
	MetadataURL       string
	SkipURLValidation bool
	AttributeMapping  string
	NameIDFormat      string
}

func Run(ctx context.Context, params RunParams) error {
	var body api.V1CreateASsoProviderJSONRequestBody
	body.Type = api.CreateProviderBodyType(params.Type)

	if params.MetadataFile != "" {
		data, err := saml.ReadMetadataFile(Fs, params.MetadataFile)
		if err != nil {
			return err
		}

		body.MetadataXml = &data
	} else if params.MetadataURL != "" {
		if !params.SkipURLValidation {
			if err := saml.ValidateMetadataURL(ctx, params.MetadataURL); err != nil {
				return errors.Errorf("%w Use --skip-url-validation to suppress this error", err)
			}
		}

		body.MetadataUrl = &params.MetadataURL
	}

	if params.AttributeMapping != "" {
		body.AttributeMapping = &struct {
			Keys map[string]struct {
				Array   *bool     "json:\"array,omitempty\""
				Default *any      "json:\"default,omitempty\""
				Name    *string   "json:\"name,omitempty\""
				Names   *[]string "json:\"names,omitempty\""
			} "json:\"keys\""
		}{}
		if err := saml.ReadAttributeMappingFile(Fs, params.AttributeMapping, body.AttributeMapping); err != nil {
			return err
		}
	}

	if params.Domains != nil {
		body.Domains = &params.Domains
	}

	if params.NameIDFormat != "" {
		body.NameIdFormat = cast.Ptr(api.CreateProviderBodyNameIdFormat(params.NameIDFormat))
	}

	resp, err := utils.GetSupabase().V1CreateASsoProviderWithResponse(ctx, params.ProjectRef, body)
	if err != nil {
		return errors.Errorf("failed to create sso provider: %w", err)
	}

	if resp.JSON201 == nil {
		if orgSlug, isGated := utils.SuggestUpgradeOnError(ctx, params.ProjectRef, "auth.saml_2", resp.StatusCode()); isGated {
			telemetry.TrackUpgradeSuggested(ctx, "auth.saml_2", orgSlug)
		}
		if resp.StatusCode() == http.StatusNotFound {
			return errors.New("SAML 2.0 support is not enabled for this project. Please enable it through the dashboard")
		}
		return errors.New("Unexpected error adding identity provider: " + string(resp.Body))
	}

	switch params.Format {
	case utils.OutputPretty:
		return render.SingleMarkdown(api.GetProviderResponse(*resp.JSON201))
	case utils.OutputEnv:
		return nil
	default:
		return utils.EncodeOutput(params.Format, os.Stdout, resp.JSON201)
	}
}
