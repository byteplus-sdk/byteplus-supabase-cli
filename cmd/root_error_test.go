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

package cmd

import (
	"errors"
	"testing"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/bytepluserr"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestCLIErrorDetailClassifiesMissingSession(t *testing.T) {
	err := &byteplusAuthError{kind: byteplus.ErrNotLoggedIn, message: "Your BytePlus session has expired or is missing."}
	detail := classifyCLIError(err, err.Error())
	assert.Equal(t, "session_expired", detail.Type)
	assert.Contains(t, detail.Suggestion, "byteplus-supabase-cli login")
}

func TestCLIErrorDetailPreservesAPIErrorDetails(t *testing.T) {
	detail := classifyCLIError(errors.New("request failed"), "request failed")
	assert.Equal(t, "error", detail.Type)
	assert.Equal(t, "request failed", detail.Message)
}

func TestCLIErrorDetailClassifiesArgumentErrors(t *testing.T) {
	detail := classifyCLIError(nil, "unknown flag: --bad-flag")
	assert.Equal(t, "invalid_argument", detail.Type)
}

func TestClassifyOfficialSDKAuthError(t *testing.T) {
	err := bytepluserr.New("Unauthenticated", "session expired", nil)
	detail, ok := classifyAuthSDKError(err)
	assert.True(t, ok)
	assert.Equal(t, "session_expired", detail.Type)
	assert.Contains(t, detail.Suggestion, "login")
}

func TestClassifyValidationErrorIsInvalidArgument(t *testing.T) {
	utils.CmdSuggestion = ""
	t.Cleanup(func() { utils.CmdSuggestion = "" })
	detail := classifyCLIError(utils.NewValidationError("--linked cannot be combined with --workspace-id"), "")
	assert.Equal(t, "invalid_argument", detail.Type)
}
