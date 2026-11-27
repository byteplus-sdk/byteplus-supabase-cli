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
	stderrors "errors"
	"testing"

	goerrors "github.com/go-errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidationErrorMatchesSentinel(t *testing.T) {
	err := NewValidationError("missing required flag: --yes")
	assert.True(t, stderrors.Is(err, ErrValidation))
	assert.Equal(t, "missing required flag: --yes", err.Error())
	// The "validation error" tag must not leak into the user-facing message.
	assert.NotContains(t, err.Error(), "validation error")
}

func TestValidationErrorfMatchesSentinel(t *testing.T) {
	err := ValidationErrorf("invalid --offset. %v.", stderrors.New("must be >= 0"))
	assert.True(t, stderrors.Is(err, ErrValidation))
	assert.Equal(t, "invalid --offset. must be >= 0.", err.Error())
}

func TestValidationErrorMatchesThroughGoErrorsWrap(t *testing.T) {
	// The CLI wraps panicked errors with go-errors; Is must still see through it.
	wrapped := goerrors.Wrap(NewValidationError("bad flag"), 0)
	assert.True(t, goerrors.Is(wrapped, ErrValidation))
}
