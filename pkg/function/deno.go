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

package function

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-errors/errors"
	"github.com/tidwall/jsonc"
)

type ImportMap struct {
	Imports map[string]string            `json:"imports"`
	Scopes  map[string]map[string]string `json:"scopes"`
	// Fallback reference for deno.json
	ImportMap string `json:"importMap"`
}

func (m *ImportMap) LoadAsDeno(imPath string, fsys fs.FS, opts ...func(string, io.Reader) error) error {
	if err := m.Load(imPath, fsys, opts...); err != nil {
		return err
	}
	if name := path.Base(imPath); isDeno(name) && m.IsReference() {
		imPath = path.Join(path.Dir(imPath), m.ImportMap)
		if err := m.Load(imPath, fsys, opts...); err != nil {
			return err
		}
	}
	return nil
}

func isDeno(name string) bool {
	return strings.EqualFold(name, "deno.json") ||
		strings.EqualFold(name, "deno.jsonc")
}

func (m *ImportMap) IsReference() bool {
	// Ref: https://github.com/denoland/deno/blob/main/cli/schemas/config-file.v1.json#L273
	return len(m.Imports) == 0 && len(m.Scopes) == 0 && len(m.ImportMap) > 0
}

func (m *ImportMap) Load(imPath string, fsys fs.FS, opts ...func(string, io.Reader) error) error {
	data, err := fs.ReadFile(fsys, filepath.FromSlash(imPath))
	if err != nil {
		return errors.Errorf("failed to load import map: %w", err)
	}
	if err := m.Parse(data); err != nil {
		return err
	}
	if err := m.Resolve(imPath); err != nil {
		return err
	}
	for _, apply := range opts {
		if err := apply(imPath, bytes.NewReader(data)); err != nil {
			return err
		}
	}
	return nil
}

func (m *ImportMap) Parse(data []byte) error {
	data = jsonc.ToJSONInPlace(data)
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&m); err != nil {
		return errors.Errorf("failed to parse import map: %w", err)
	}
	return nil
}

func (m *ImportMap) Resolve(imPath string) error {
	// Resolve all paths relative to current file
	for k, v := range m.Imports {
		m.Imports[k] = resolveHostPath(imPath, v)
	}
	resolvedScopes := make(map[string]map[string]string, len(m.Scopes))
	for module, mapping := range m.Scopes {
		resolvedModule := resolveHostPath(imPath, module)
		resolvedMapping := make(map[string]string, len(mapping))
		for k, v := range mapping {
			resolvedMapping[k] = resolveHostPath(imPath, v)
		}
		resolvedScopes[resolvedModule] = resolvedMapping
		if resolvedModule != module {
			resolvedScopes[module] = resolvedMapping
		}
	}
	m.Scopes = resolvedScopes
	return nil
}

func resolveHostPath(jsonPath, hostPath string) string {
	// Leave absolute paths unchanged
	if path.IsAbs(hostPath) {
		return hostPath
	}
	// Leave URLs unchanged
	if parsed, err := url.Parse(hostPath); err == nil && len(parsed.Scheme) > 0 {
		return hostPath
	}
	resolved := path.Join(path.Dir(jsonPath), hostPath)
	// Directory imports need to be suffixed with /
	// Ref: https://deno.com/manual@v1.33.0/basics/import_maps
	if strings.HasSuffix(hostPath, "/") {
		resolved += "/"
	}
	// Relative imports must be prefixed with ./ or ../
	if !path.IsAbs(resolved) {
		resolved = "./" + resolved
	}
	return resolved
}

// Ref: https://regex101.com/r/DfBdJA/1
var importPathPattern = regexp.MustCompile(`(?i)(?:import|export)\s+(?:type\s+)?(?:{[^{}]+}|.*?)\s*(?:from)?\s*['"](.*?)['"]|import\(\s*['"](.*?)['"]\)`)

func (importMap *ImportMap) WalkImportPaths(srcPath string, readFile func(curr string, w io.Writer) error) error {
	seen := map[string]struct{}{}
	// DFS because it's more efficient to pop from end of array
	q := make([]string, 1)
	q[0] = srcPath
	for len(q) > 0 {
		curr := q[len(q)-1]
		q = q[:len(q)-1]
		// Assume no file is symlinked
		if _, ok := seen[curr]; ok {
			continue
		}
		seen[curr] = struct{}{}
		// Read into memory for regex match later
		var buf bytes.Buffer
		if err := readFile(curr, &buf); errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "WARN:", err)
			continue
		} else if err != nil {
			return err
		}
		// Traverse all modules imported by the current source file
		for _, matches := range importPathPattern.FindAllStringSubmatch(buf.String(), -1) {
			if len(matches) < 3 {
				continue
			}
			// Matches 'from' clause if present, else fallback to 'import'
			mod := matches[1]
			if len(mod) == 0 {
				mod = matches[2]
			}
			mod = strings.TrimSpace(mod)
			// Substitute from the longest matching import-map scope or import.
			mod, substituted := importMap.resolve(curr, mod)
			// Ignore URLs and directories, assuming no sloppy imports
			// https://github.com/denoland/deno/issues/2506#issuecomment-2727635545
			if len(path.Ext(mod)) == 0 {
				continue
			}
			// Deno import path must begin with one of these prefixes
			if !isRelPath(mod) && !isAbsPath(mod) {
				continue
			}
			if isRelPath(mod) && !substituted {
				mod = path.Join(path.Dir(curr), mod)
			}
			// Cleans import path to help detect duplicates
			q = append(q, path.Clean(mod))
		}
	}
	return nil
}

func (importMap *ImportMap) resolve(currentPath, specifier string) (string, bool) {
	if scope, ok := importMap.longestScope(currentPath); ok {
		if resolved, matched := substituteImport(scope, specifier); matched {
			return resolved, true
		}
	}
	return substituteImport(importMap.Imports, specifier)
}

func (importMap *ImportMap) longestScope(currentPath string) (map[string]string, bool) {
	var selected map[string]string
	selectedLength := -1
	for scope, mapping := range importMap.Scopes {
		if scope == currentPath ||
			(strings.HasSuffix(scope, "/") && strings.HasPrefix(currentPath, scope)) {
			if len(scope) > selectedLength {
				selected = mapping
				selectedLength = len(scope)
			}
		}
	}
	return selected, selected != nil
}

func substituteImport(mappings map[string]string, specifier string) (string, bool) {
	var selectedKey, selectedValue string
	for key, value := range mappings {
		if key == specifier {
			if len(key) > len(selectedKey) {
				selectedKey, selectedValue = key, value
			}
			continue
		}
		if strings.HasSuffix(key, "/") &&
			strings.HasPrefix(specifier, key) &&
			strings.HasSuffix(value, "/") &&
			len(key) > len(selectedKey) {
			selectedKey, selectedValue = key, value
		}
	}
	if selectedKey == "" {
		return specifier, false
	}
	return selectedValue + specifier[len(selectedKey):], true
}

func isRelPath(mod string) bool {
	return strings.HasPrefix(mod, "./") || strings.HasPrefix(mod, "../")
}

func isAbsPath(mod string) bool {
	return strings.HasPrefix(mod, "/")
}
