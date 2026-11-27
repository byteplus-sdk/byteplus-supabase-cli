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

package utils

import (
	"net/url"
	"strings"
)

type SecretKind string

const (
	SecretKindGeneric     SecretKind = "generic"
	SecretKindAPIKey      SecretKind = "api_key"
	SecretKindAccessToken SecretKind = "access_token"
	SecretKindJWT         SecretKind = "jwt"
	SecretKindPassword    SecretKind = "password"
)

type MaskedValue string

type SecretValue struct {
	kind  SecretKind
	value string
}

func NewSecretValue(kind SecretKind, value string) SecretValue {
	return SecretValue{kind: kind, value: value}
}

func (value SecretValue) Masked() MaskedValue {
	return MaskedValue(maskSecret(value.kind, value.value))
}

func (value SecretValue) Render(reveal bool) string {
	if reveal {
		return value.value
	}
	return string(value.Masked())
}

func MaskSecret(kind SecretKind, value string) string {
	return string(NewSecretValue(kind, value).Masked())
}

func maskSecret(kind SecretKind, value string) string {
	if value == "" || value == "******" || value == "[REDACTED]" {
		return value
	}
	if kind == SecretKindPassword || kind == SecretKindJWT || kind == SecretKindAccessToken {
		return "[REDACTED]"
	}
	if kind == SecretKindAPIKey {
		return "****"
	}
	if len(value) <= 8 {
		return "****"
	}
	return value[:3] + "****" + value[len(value)-3:]
}

func MaskConnectionString(value string, reveal bool) string {
	if reveal {
		return value
	}
	for _, scheme := range []string{"postgresql://", "postgres://"} {
		index := strings.Index(value, scheme)
		if index < 0 {
			continue
		}
		prefix := value[:index]
		raw := value[index:]
		parsed, err := url.Parse(raw)
		if err != nil || parsed.User == nil {
			continue
		}
		if _, hasPassword := parsed.User.Password(); !hasPassword {
			continue
		}
		username := parsed.User.Username()
		parsed.User = url.UserPassword(username, "****")
		masked := parsed.String()
		masked = strings.ReplaceAll(masked, "%2A%2A%2A%2A", "****")
		return prefix + masked
	}
	return value
}
