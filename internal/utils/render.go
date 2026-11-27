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
	"fmt"
	"time"
)

const (
	layoutVersion = "20060102150405"
	layoutHuman   = "2006-01-02 15:04:05"
	// layoutHumanZone is the canonical layout for timestamps shown in the
	// caller's local timezone. It carries a single numeric offset (-0700) and
	// deliberately omits the "MST" zone abbreviation: for zones without a
	// symbolic name Go renders the abbreviation as the offset too, so
	// "-0700 MST" produces duplicated timezones like "+0800 +08".
	layoutHumanZone = "2006-01-02 15:04:05 -0700"
)

func FormatTime(t time.Time) string {
	return t.UTC().Format(layoutHuman)
}

// FormatTimeLocal renders t in the local timezone using the canonical human
// layout with a single numeric offset. Use it when the wall-clock time matters
// to the reader (for example a session expiry) rather than UTC.
func FormatTimeLocal(t time.Time) string {
	return t.Local().Format(layoutHumanZone)
}

func FormatTimestamp(timestamp string) string {
	return parse(time.RFC3339, timestamp)
}

func FormatTimestampVersion(timestamp string) string {
	return parse(layoutVersion, timestamp)
}

func parse(layout, value string) string {
	t, err := time.Parse(layout, value)
	if err != nil {
		fmt.Fprintln(GetDebugLogger(), err)
		return value
	}
	return FormatTime(t)
}

var regionMap = map[string]string{
	"ap-east-1":      "East Asia (Hong Kong)",
	"ap-northeast-1": "Northeast Asia (Tokyo)",
	"ap-northeast-2": "Northeast Asia (Seoul)",
	"ap-south-1":     "South Asia (Mumbai)",
	"ap-southeast-1": "Southeast Asia (Singapore)",
	"ap-southeast-2": "Oceania (Sydney)",
	"ca-central-1":   "Canada (Central)",
	"eu-central-1":   "Central EU (Frankfurt)",
	"eu-central-2":   "Central Europe (Zurich)",
	"eu-north-1":     "North EU (Stockholm)",
	"eu-west-1":      "West EU (Ireland)",
	"eu-west-2":      "West Europe (London)",
	"eu-west-3":      "West EU (Paris)",
	"sa-east-1":      "South America (São Paulo)",
	"us-east-1":      "East US (North Virginia)",
	"us-east-2":      "East US (Ohio)",
	"us-west-1":      "West US (North California)",
	"us-west-2":      "West US (Oregon)",
}

func FormatRegion(region string) string {
	if readable, ok := regionMap[region]; ok {
		return readable
	}
	return region
}
