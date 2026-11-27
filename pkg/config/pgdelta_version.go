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

package config

import "strings"

// DefaultPgDeltaNpmVersion is the npm dist-tag/version used for @supabase/pg-delta
// when supabase/.temp/pgdelta-version is absent or empty.
const DefaultPgDeltaNpmVersion = "1.0.0-alpha.22"

const pgDeltaNpmVersionPlaceholder = "1.0.0-alpha.20"

// EffectivePgDeltaNpmVersion returns the pg-delta npm version from loaded config,
// or DefaultPgDeltaNpmVersion when unset (e.g. before Load or empty field).
func EffectivePgDeltaNpmVersion(c Config) string {
	if c == nil {
		return DefaultPgDeltaNpmVersion
	}
	if c.Experimental.PgDelta != nil {
		if v := strings.TrimSpace(c.Experimental.PgDelta.NpmVersion); v != "" {
			return v
		}
	}
	return DefaultPgDeltaNpmVersion
}

// InterpolatePgDeltaScript substitutes pg delta npm version placeholders in embedded TS.
func InterpolatePgDeltaScript(c Config, script string) string {
	return strings.ReplaceAll(script, pgDeltaNpmVersionPlaceholder, EffectivePgDeltaNpmVersion(c))
}
