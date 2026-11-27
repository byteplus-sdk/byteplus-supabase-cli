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

package bearerjwt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/config"
	"github.com/go-errors/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, claims jwt.Claims, w io.Writer, fsys afero.Fs) error {
	if err := flags.LoadConfig(fsys); err != nil {
		return err
	}
	key, err := getSigningKey(ctx)
	if err != nil {
		return err
	}
	token, err := config.GenerateAsymmetricJWT(*key, claims)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, token)
	return nil
}

func getSigningKey(ctx context.Context) (*config.JWK, error) {
	console := utils.NewConsole()
	if len(utils.Config.Auth.SigningKeysPath) == 0 {
		title := "Enter your signing key in JWK format (or leave blank to use local default): "
		kid, err := console.PromptText(ctx, title)
		if err != nil {
			return nil, err
		}
		if len(kid) == 0 && len(utils.Config.Auth.SigningKeys) > 0 {
			return &utils.Config.Auth.SigningKeys[0], nil
		}
		key := config.JWK{}
		if err := json.Unmarshal([]byte(kid), &key); err != nil {
			return nil, errors.Errorf("failed to parse JWK: %w", err)
		}
		return &key, nil
	}
	// Allow manual kid entry on CI
	if !console.IsTTY {
		title := "Enter the kid of your signing key (or leave blank to use the first one): "
		kid, err := console.PromptText(ctx, title)
		if err != nil {
			return nil, err
		}
		for i, k := range utils.Config.Auth.SigningKeys {
			if k.KeyID == kid {
				return &utils.Config.Auth.SigningKeys[i], nil
			}
		}
		if len(kid) == 0 && len(utils.Config.Auth.SigningKeys) > 0 {
			return &utils.Config.Auth.SigningKeys[0], nil
		}
		return nil, errors.Errorf("signing key not found: %s", kid)
	}
	// Let user choose from a list of signing keys
	items := make([]utils.PromptItem, len(utils.Config.Auth.SigningKeys))
	for i, k := range utils.Config.Auth.SigningKeys {
		items[i] = utils.PromptItem{
			Index:   i,
			Summary: k.KeyID,
			Details: fmt.Sprintf("%s (%s)", k.Algorithm, strings.Join(k.KeyOps, ",")),
		}
	}
	choice, err := utils.PromptChoice(ctx, "Select a signing key:", items)
	if err != nil {
		return nil, err
	}
	fmt.Fprintln(os.Stderr, "Selected key ID:", choice.Summary)
	return &utils.Config.Auth.SigningKeys[choice.Index], nil
}
