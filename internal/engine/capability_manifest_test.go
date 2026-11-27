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

package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/stretchr/testify/require"
)

type capabilityManifestForEngine struct {
	Engines []string `json:"engines"`
}

func TestCapabilityManifestEnginesMatchProviderRegistry(t *testing.T) {
	_, source, _, ok := runtime.Caller(0)
	require.True(t, ok)
	body, err := os.ReadFile(filepath.Join(filepath.Dir(source), "..", "..", "capability-manifest.json"))
	require.NoError(t, err)
	var manifest capabilityManifestForEngine
	require.NoError(t, json.Unmarshal(body, &manifest))

	// Every engine the manifest advertises must also pass the IsManageableEngine
	// gate, otherwise the CLI promises an engine it rejects at runtime. Supabase
	// additionally needs a provider registered here.
	for _, engineName := range manifest.Engines {
		require.True(t, byteplus.IsManageableEngine(engineName), engineName)
		if engineName == byteplus.EngineTypeSupabase {
			_, ok := registry[engineName]
			require.True(t, ok, engineName)
		}
	}
}
