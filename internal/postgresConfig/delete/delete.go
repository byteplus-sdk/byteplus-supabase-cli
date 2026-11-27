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
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/postgresConfig/get"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, projectRef string, configKeys []string, noRestart bool, fsys afero.Fs) error {
	// 1. Get current config
	currentConfig, err := get.GetCurrentPostgresConfig(ctx, projectRef)
	if err != nil {
		return err
	}

	// 2. Remove specified keys
	for _, key := range configKeys {
		delete(currentConfig, strings.TrimSpace(key))
	}

	// 3. Update config with removed keys
	if noRestart {
		currentConfig["restart_database"] = false
	}
	bts, err := json.Marshal(currentConfig)
	if err != nil {
		return errors.Errorf("failed to serialize config overrides: %w", err)
	}

	resp, err := utils.GetSupabase().V1UpdatePostgresConfigWithBodyWithResponse(ctx, projectRef, "application/json", bytes.NewReader(bts))
	if err != nil {
		return errors.Errorf("failed to delete config overrides: %w", err)
	} else if resp.JSON200 == nil {
		return errors.Errorf("unexpected delete config overrides status %d: %s", resp.StatusCode(), string(resp.Body))
	}

	var config map[string]any
	err = json.Unmarshal(resp.Body, &config)
	if err != nil {
		return errors.Errorf("failed to unmarshal delete response: %w", err)
	}
	return get.PrintOutPostgresConfigOverrides(config)
}
