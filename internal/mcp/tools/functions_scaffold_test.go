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

package tools

import (
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/deploy"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/gateway"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func scaffoldFileByName(files []gateway.File, name string) (gateway.File, bool) {
	for _, f := range files {
		if f.Name == name {
			return f, true
		}
	}
	return gateway.File{}, false
}

func TestEnsurePythonScaffold(t *testing.T) {
	t.Run("injects run.sh and requirements for python", func(t *testing.T) {
		files := []gateway.File{{Name: "app.py", Content: "print('hi')"}}
		got := ensurePythonScaffold(files, deploy.RuntimePython312, "")

		run, ok := scaffoldFileByName(got, "run.sh")
		require.True(t, ok, "run.sh should be injected")
		assert.Contains(t, run.Content, "uvicorn app:app")

		req, ok := scaffoldFileByName(got, "requirements.txt")
		require.True(t, ok, "requirements.txt should be injected")
		assert.Contains(t, req.Content, "uvicorn[standard]")
	})

	t.Run("leaves non-python runtimes untouched", func(t *testing.T) {
		files := []gateway.File{{Name: "index.ts", Content: "export default {}"}}
		got := ensurePythonScaffold(files, deploy.RuntimeNativeNode20, "")
		assert.Len(t, got, 1)
		_, ok := scaffoldFileByName(got, "run.sh")
		assert.False(t, ok, "run.sh must not be injected for node runtime")
	})

	t.Run("honours caller-supplied requirements override", func(t *testing.T) {
		files := []gateway.File{{Name: "app.py", Content: "print('hi')"}}
		got := ensurePythonScaffold(files, deploy.RuntimePython310, "flask\nrequests")

		req, ok := scaffoldFileByName(got, "requirements.txt")
		require.True(t, ok)
		assert.Equal(t, "flask\nrequests\n", req.Content)
		assert.NotContains(t, req.Content, "uvicorn")
	})

	t.Run("does not overwrite caller-supplied scaffold files", func(t *testing.T) {
		files := []gateway.File{
			{Name: "app.py", Content: "print('hi')"},
			{Name: "run.sh", Content: "custom launcher"},
			{Name: "requirements.txt", Content: "numpy"},
		}
		got := ensurePythonScaffold(files, deploy.RuntimePython39, "ignored")
		assert.Len(t, got, 3)

		run, _ := scaffoldFileByName(got, "run.sh")
		assert.Equal(t, "custom launcher", run.Content)
		req, _ := scaffoldFileByName(got, "requirements.txt")
		assert.Equal(t, "numpy", req.Content)
	})
}
