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

import (
	_ "embed"
	"regexp"

	"github.com/go-errors/errors"
	"github.com/go-viper/mapstructure/v2"
)

const (
	pg13  = "supabase/postgres:13.3.0"
	pg14  = "supabase/postgres:14.1.0.89"
	pg15  = "supabase/postgres:15.8.1.085"
	deno1 = "supabase/edge-runtime:v1.68.4"
)

type images struct {
	Pg string `mapstructure:"pg"`
	// Append to Services when adding new dependencies below
	Kong        string `mapstructure:"kong"`
	Inbucket    string `mapstructure:"mailpit"`
	Postgrest   string `mapstructure:"postgrest"`
	Pgmeta      string `mapstructure:"pgmeta"`
	Studio      string `mapstructure:"studio"`
	ImgProxy    string `mapstructure:"imgproxy"`
	EdgeRuntime string `mapstructure:"edgeruntime"`
	Vector      string `mapstructure:"vector"`
	Supavisor   string `mapstructure:"supavisor"`
	Gotrue      string `mapstructure:"gotrue"`
	Realtime    string `mapstructure:"realtime"`
	Storage     string `mapstructure:"storage"`
	Logflare    string `mapstructure:"logflare"`
	// Append to Jobs when adding new dependencies below
	Differ  string `mapstructure:"differ"`
	Migra   string `mapstructure:"migra"`
	PgProve string `mapstructure:"pgprove"`
}

var (
	//go:embed templates/Dockerfile
	dockerImage  string
	imagePattern = regexp.MustCompile(`(?i)FROM\s+([^\s]+)\s+AS\s+([^\s]+)`)
	Images       images
)

func init() {
	matches := imagePattern.FindAllStringSubmatch(dockerImage, -1)
	result := make(map[string]string, len(matches))
	for _, m := range matches {
		if len(m) == 3 {
			result[m[2]] = m[1]
		}
	}
	if err := mapstructure.Decode(result, &Images); err != nil {
		panic(errors.Errorf("failed to decode images: %w", err))
	}
}

func (s images) Services() []string {
	return []string{
		s.Gotrue,
		s.Realtime,
		s.Storage,
		s.ImgProxy,
		s.Kong,
		s.Inbucket,
		s.Postgrest,
		s.Pgmeta,
		s.Studio,
		s.EdgeRuntime,
		s.Logflare,
		s.Vector,
		s.Supavisor,
	}
}
