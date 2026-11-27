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

package byteplus

import (
	"context"

	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

// ErrNotLoggedIn reports that no BytePlus Auth session is stored — the state
// every user starts in. Commands match on it to tell the user to log in
// instead of surfacing the auth SDK's internals.
var ErrNotLoggedIn = errors.New("not logged in to BytePlus")

// Config is a resolved session for one Client: a credential and the region it
// belongs to.
//
// Region is the only dimension. ByteAIDAP serves a whole region from one
// gateway and its Actions answer for all of it, so there is nothing else for a
// client to be scoped by — not even at creation time, since CreateWorkspace
// takes no region either. A region is only ever read back off a workspace, as
// a fact about where the backend put it.
type Config struct {
	JWTToken        string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Region          string
	Endpoint        string
	IAMEndpoint     string
	// CallerService is the ServiceCode declared when the Signin client was
	// registered. Calls made with Signin-issued STS must carry it so the
	// gateway can match the token's openapi scope to the calling service.
	CallerService string
}

// ConfigSet is an alias kept for callers that resolve a session once and hand
// it to helpers. It carries exactly what Config does.
type ConfigSet = Config

// SiteConfig returns the session itself. It reads as the region-scoped client
// at call sites that used to pick a region out of a set.
func (c Config) SiteConfig() Config { return c }

// LoadConfigFromEnv resolves the session every call goes through.
func LoadConfigFromEnv() (Config, error) {
	return LoadConfigSetFromEnv()
}

// LoadConfigSetFromEnv resolves the region in effect and a credential for it.
// It makes no API call of its own.
func LoadConfigSetFromEnv() (Config, error) {
	cfg, err := ResolveConfig(context.Background())
	if err != nil {
		return Config{}, err
	}
	return Config{
		AccessKeyID:     cfg.AccessKeyID,
		SecretAccessKey: cfg.SecretAccessKey,
		SessionToken:    cfg.SessionToken,
		Region:          cfg.Region,
		Endpoint:        cfg.Endpoint,
		IAMEndpoint:     cfg.IAMEndpoint,
	}, nil
}

// HasCredentialsEnv reports whether a BytePlus Auth session is available.
func HasCredentialsEnv() bool {
	_, err := JWTToken(context.Background())
	return err == nil
}

// RequireSession reports an error (with login guidance) when no BytePlus Auth
// session is available.
func RequireSession(fsys afero.Fs) error {
	_ = fsys
	_, err := JWTToken(context.Background())
	return err
}

// RequireAccessKeysEnv reports an error (with login guidance) when no
// BytePlus Auth session is available. Named RequireAccessKeysEnv for
// call-site compatibility with the pre-JWT AK/SK world.
func RequireAccessKeysEnv() error {
	_, err := LoadConfigSetFromEnv()
	return err
}
