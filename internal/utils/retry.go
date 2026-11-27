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
	"context"
	"fmt"
	"os"
	"time"

	"github.com/cenkalti/backoff/v4"
)

const maxRetries = 8

func NewBackoffPolicy(ctx context.Context) backoff.BackOffContext {
	b := backoff.NewExponentialBackOff(backoff.WithInitialInterval(3 * time.Second))
	return backoff.WithContext(backoff.WithMaxRetries(b, maxRetries), ctx)
}

func NewErrorCallback(callbacks ...func(attempt uint) error) backoff.Notify {
	failureCount := uint(0)
	logger := GetDebugLogger()
	return func(err error, d time.Duration) {
		failureCount += 1
		if failureCount*3 > maxRetries {
			logger = os.Stderr
		}
		for _, cb := range callbacks {
			if err := cb(failureCount); err != nil {
				fmt.Fprintln(logger, err)
			}
		}
		fmt.Fprintln(logger, err)
		fmt.Fprintf(logger, "Retry (%d/%d): ", failureCount, maxRetries)
	}
}
