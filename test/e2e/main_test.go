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

//go:build live_e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	os.Exit(runMain(m))
}

// runMain wraps the provision → run → teardown lifecycle so teardown always
// executes (os.Exit in TestMain would skip deferred calls).
func runMain(m *testing.M) int {
	if err := initHarness(); err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		return 1
	}
	defer os.RemoveAll(h.workDir)

	ctx := context.Background()
	if h.workspaceID != "" {
		fmt.Fprintf(os.Stderr, "e2e: reusing workspace %s (%s set) — it will not be deleted\n", h.workspaceID, envWorkspace)
	} else if err := provisionWorkspace(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "e2e: setup failed:", err)
		return 1
	}

	code := m.Run()

	switch {
	case !h.provisioned:
		// Reused workspace — never delete what we did not create.
	case !h.autoDelete:
		printManualCleanup()
	default:
		if err := deleteWorkspace(ctx); err != nil {
			// With opt-in teardown a leaked workspace must fail the run
			// loudly: it costs money until a sweep catches it.
			fmt.Fprintln(os.Stderr, "e2e: teardown failed:", err)
			if code == 0 {
				code = 1
			}
		} else {
			fmt.Fprintf(os.Stderr, "e2e: deleted workspace %s\n", h.workspaceID)
		}
	}
	return code
}
