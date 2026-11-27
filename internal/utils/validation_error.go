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
	"fmt"
)

// ErrValidation marks an error as a purely client-side validation failure —
// a bad flag value, a missing argument, or mutually exclusive options — that
// is detected before any network or API call is made.
//
// Errors matching it via errors.Is must not be decorated with internal
// troubleshooting hints because they are user input errors.
var ErrValidation = stderrors.New("validation error")

// ValidationError is a client-side validation failure. Its Error() returns the
// caller-supplied message verbatim (without the "validation error" prefix),
// while errors.Is(err, ErrValidation) reports true so the error can be
// classified as invalid input rather than a request failure.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
}

// NewValidationError builds a ValidationError from a fixed message.
func NewValidationError(message string) error {
	return &ValidationError{Message: message}
}

// ValidationErrorf builds a ValidationError from a formatted message.
func ValidationErrorf(format string, a ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, a...)}
}
