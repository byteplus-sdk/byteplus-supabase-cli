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

package skills

import (
	"fmt"
	"sync/atomic"
)

// StaleNotice signals that the locally installed skill version no longer matches
// the running CLI binary. Current is the last synced version, Target is the
// running binary version.
type StaleNotice struct {
	Current string
	Target  string
}

// Message is a single-line, agent-parseable hint pointing at the fix command.
func (n *StaleNotice) Message() string {
	return fmt.Sprintf(
		"The %s skill (synced for v%s) is out of date for %s v%s. Update it with: %s",
		Name(), normalizeVersion(n.Current), cliName(), normalizeVersion(n.Target), InstallCommand(),
	)
}

// InstallCommand returns the user-facing command that (re)installs the skill.
func InstallCommand() string { return cliName() + " skills install" }

// CLIName returns the binary name users type.
func CLIName() string { return cliName() }

func cliName() string {
	return "byteplus-supabase-cli"
}

// pending holds the latest stale notice for this process.
var pending atomic.Pointer[StaleNotice]

// SetPending stores a stale notice; pass nil to clear.
func SetPending(n *StaleNotice) { pending.Store(n) }

// GetPending returns the pending stale notice, or nil.
func GetPending() *StaleNotice { return pending.Load() }
