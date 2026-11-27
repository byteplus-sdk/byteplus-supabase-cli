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

package config

import (
	"strings"

	v1API "github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/diff"
)

type (
	api struct {
		Enabled         bool     `toml:"enabled" json:"enabled"`
		Schemas         []string `toml:"schemas" json:"schemas"`
		ExtraSearchPath []string `toml:"extra_search_path" json:"extra_search_path"`
		MaxRows         uint     `toml:"max_rows" json:"max_rows"`
		// Local only config
		Image     string  `toml:"-" json:"-"`
		KongImage string  `toml:"-" json:"-"`
		Port      uint16  `toml:"port" json:"port"`
		Tls       tlsKong `toml:"tls" json:"tls"`
		// TODO: replace [auth|studio].api_url
		ExternalUrl string `toml:"external_url" json:"external_url"`
	}

	tlsKong struct {
		Enabled     bool   `toml:"enabled" json:"enabled"`
		CertPath    string `toml:"cert_path" json:"cert_path"`
		CertContent []byte `toml:"-" json:"-"`
		KeyPath     string `toml:"key_path" json:"key_path"`
		KeyContent  []byte `toml:"-" json:"-"`
	}
)

func (a *api) ToUpdatePostgrestConfigBody() v1API.V1UpdatePostgrestConfigBody {
	body := v1API.V1UpdatePostgrestConfigBody{}

	// When the api is disabled, remote side it just set the dbSchema to an empty value
	if !a.Enabled {
		body.DbSchema = cast.Ptr("")
		return body
	}

	// Convert Schemas to a comma-separated string
	if len(a.Schemas) > 0 {
		schemas := strings.Join(a.Schemas, ",")
		body.DbSchema = &schemas
	}

	// Convert ExtraSearchPath to a comma-separated string
	body.DbExtraSearchPath = cast.Ptr(strings.Join(a.ExtraSearchPath, ","))

	// Convert MaxRows to int pointer
	if a.MaxRows > 0 {
		body.MaxRows = cast.Ptr(cast.UintToInt(a.MaxRows))
	}

	// Note: DbPool is not present in the Api struct, so it's not set here
	return body
}

func (a *api) FromRemoteApiConfig(remoteConfig v1API.PostgrestConfigWithJWTSecretResponse) {
	if a.Enabled = len(remoteConfig.DbSchema) > 0; !a.Enabled {
		return
	}

	// Update Schemas if present in remoteConfig
	a.Schemas = strToArr(remoteConfig.DbSchema)
	// TODO: use slices.Map when upgrade go version
	for i, schema := range a.Schemas {
		a.Schemas[i] = strings.TrimSpace(schema)
	}

	// Update ExtraSearchPath if present in remoteConfig
	a.ExtraSearchPath = strToArr(remoteConfig.DbExtraSearchPath)
	for i, path := range a.ExtraSearchPath {
		a.ExtraSearchPath[i] = strings.TrimSpace(path)
	}

	// Update MaxRows if present in remoteConfig
	a.MaxRows = cast.IntToUint(remoteConfig.MaxRows)
}

func (a *api) DiffWithRemote(remoteConfig v1API.PostgrestConfigWithJWTSecretResponse) ([]byte, error) {
	copy := *a
	// Convert the config values into easily comparable remoteConfig values
	currentValue, err := ToTomlBytes(copy)
	if err != nil {
		return nil, err
	}
	copy.FromRemoteApiConfig(remoteConfig)
	remoteCompare, err := ToTomlBytes(copy)
	if err != nil {
		return nil, err
	}
	return diff.Diff("remote[api]", remoteCompare, "local[api]", currentValue), nil
}
