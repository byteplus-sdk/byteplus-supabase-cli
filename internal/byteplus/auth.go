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
)

type AuthStatus struct {
	Authenticated bool
	Region        string
	Identity      string
	AuthType      string
	ExpiresAt     string
}

func JWTToken(ctx context.Context) (string, error) {
	cfg, err := ResolveConfig(ctx)
	if err != nil {
		return "", err
	}
	return cfg.SessionToken, nil
}

func CurrentUserIdentifiers(ctx context.Context) ([]string, error) {
	profile, err := LoadCurrentProfile()
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, errors.New("current BytePlus user is unavailable")
	}
	values := make([]string, 0, 2)
	if profile.LoginSession != "" {
		values = append(values, profile.LoginSession)
	}
	if profile.Name != "" {
		values = append(values, profile.Name)
	}
	if len(values) == 0 {
		return nil, errors.New("current BytePlus user has no usable owner identity")
	}
	return values, nil
}
