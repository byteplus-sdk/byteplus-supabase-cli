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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSecretValueRendering(t *testing.T) {
	value := NewSecretValue(SecretKindAPIKey, "sk_test_123456789")
	require.Equal(t, "****", string(value.Masked()))
	require.Equal(t, "****", value.Render(false))
	require.Equal(t, "sk_test_123456789", value.Render(true))
}

func TestSensitiveSecretKindsAreFullyRedacted(t *testing.T) {
	for _, kind := range []SecretKind{SecretKindPassword, SecretKindJWT, SecretKindAccessToken} {
		require.Equal(t, "[REDACTED]", MaskSecret(kind, "secret-value"))
	}
}

func TestMaskConnectionString(t *testing.T) {
	value := "postgresql://admin:secret@db.example.com:5432/postgres?sslmode=require"
	require.Equal(t, "postgresql://admin:****@db.example.com:5432/postgres?sslmode=require", MaskConnectionString(value, false))
	require.Equal(t, value, MaskConnectionString(value, true))
}
