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

package deploy

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/gateway"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/function"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

const (
	RuntimeAuto         = "auto"
	RuntimeDeno         = "deno"
	RuntimeNativeNode20 = "native-node20/v1"
	RuntimePython39     = "native-python3.9/v1"
	RuntimePython310    = "native-python3.10/v1"
	RuntimePython312    = "native-python3.12/v1"
)

// NativeRuntimes maps each supported native Edge Function runtime to its default
// entrypoint file. Single source of truth for "which native runtimes exist and
// their entrypoints", shared by the deploy command and the MCP deploy tool.
var NativeRuntimes = map[string]string{
	RuntimeNativeNode20: defaultBytePlusEntrypoint(RuntimeNativeNode20),
	RuntimePython39:     defaultBytePlusEntrypoint(RuntimePython39),
	RuntimePython310:    defaultBytePlusEntrypoint(RuntimePython310),
	RuntimePython312:    defaultBytePlusEntrypoint(RuntimePython312),
}

// RunBytePlus deploys local Functions to the selected branch gateway.
func RunBytePlus(ctx context.Context, client *byteplus.Client, target resources.ResourceContext, slugs []string, runtime string, noVerifyJWT *bool, importMapPath string, fsys afero.Fs) error {
	if err := flags.LoadConfig(fsys); err != nil {
		return err
	}
	if len(slugs) > 0 {
		for _, slug := range slugs {
			if err := utils.ValidateFunctionSlug(slug); err != nil {
				return err
			}
		}
	} else {
		var err error
		slugs, err = getBytePlusFunctionSlugs(fsys)
		if err != nil {
			return err
		}
	}
	if len(slugs) == 0 {
		return errors.Errorf("No Functions specified or found in %s", utils.Bold(utils.FunctionsDir))
	}
	access, err := client.ResolvePgMetaAccess(ctx, target.WorkspaceID, target.BranchID)
	if err != nil {
		return err
	}
	deployed := make([]string, 0, len(slugs))
	for _, slug := range slugs {
		if isBytePlusFunctionDisabled(slug) {
			fmt.Fprintln(os.Stderr, "Skipping disabled Function:", slug)
			continue
		}
		runtimeValue, err := normalizeBytePlusRuntime(slug, runtime, fsys)
		if err != nil {
			return err
		}
		if err := deployBytePlusFunction(ctx, access, target.WorkspaceID, slug, runtimeValue, noVerifyJWT, importMapPath, fsys); err != nil {
			return err
		}
		deployed = append(deployed, slug)
	}
	if len(deployed) == 0 {
		return errors.New("All Functions are disabled.")
	}
	fmt.Printf("Deployed Functions on project %s: %s\n", utils.Aqua(target.WorkspaceID), strings.Join(deployed, ", "))
	return nil
}

func deployBytePlusFunction(ctx context.Context, access byteplus.PgMetaAccess, workspaceID, slug, runtime string, noVerifyJWT *bool, importMapPath string, fsys afero.Fs) error {
	fmt.Fprintln(os.Stderr, "Deploying Function:", utils.Bold(slug))
	entrypointPath, importMap, verifyJWT, err := byteplusFunctionMetadata(slug, runtime, noVerifyJWT, importMapPath)
	if err != nil {
		return err
	}
	files, err := collectBytePlusFunctionFiles(slug, entrypointPath, importMap, fsys)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.Errorf("No files found in %s", utils.Bold(filepath.Join(utils.FunctionsDir, slug)))
	}
	_, err = gateway.Deploy(ctx, access, gateway.DeployRequest{
		ProjectRef: workspaceID,
		Slug:       slug,
		Metadata: gateway.DeployMetadata{
			EntrypointPath: entrypointPath,
			Name:           slug,
			Runtime:        runtime,
			VerifyJWT:      &verifyJWT,
			ImportMapPath:  importMap,
		},
		Files: files,
	})
	return err
}

func byteplusFunctionMetadata(slug, runtime string, noVerifyJWT *bool, importMapPath string) (string, string, bool, error) {
	functionConfig, hasConfig := utils.Config.Functions[slug]
	if !hasConfig {
		functionConfig.Enabled = true
		functionConfig.VerifyJWT = true
	}
	entrypoint := functionConfig.Entrypoint
	if entrypoint == "" {
		entrypoint = defaultBytePlusEntrypoint(runtime)
	} else {
		entrypoint = trimFunctionPath(slug, filepath.ToSlash(entrypoint))
	}
	importMap := importMapPath
	if importMap == "" {
		importMap = functionConfig.ImportMap
	}
	if importMap != "" {
		if !filepath.IsAbs(importMap) {
			importMap = filepath.Join(utils.CurrentDirAbs, importMap)
		}
		importMap = trimFunctionPath(slug, filepath.ToSlash(importMap))
	}
	verifyJWT := true
	if hasConfig {
		verifyJWT = functionConfig.VerifyJWT
	}
	if noVerifyJWT != nil {
		verifyJWT = !*noVerifyJWT
	}
	return filepath.ToSlash(entrypoint), filepath.ToSlash(importMap), verifyJWT, nil
}

func isBytePlusFunctionDisabled(slug string) bool {
	functionConfig, ok := utils.Config.Functions[slug]
	return ok && !functionConfig.Enabled
}

func collectBytePlusFunctionFiles(slug, entrypoint, importMap string, fsys afero.Fs) ([]gateway.File, error) {
	functionDir := path.Join(utils.FunctionsDir, slug)
	functionsRoot := path.Clean(utils.FunctionsDir)
	files := make([]gateway.File, 0)
	importMapPath := ""
	if importMap != "" {
		importMapPath = path.Clean(filepath.ToSlash(importMap))
		if _, err := fsys.Stat(filepath.FromSlash(importMapPath)); err != nil {
			importMapPath = path.Join(functionDir, importMapPath)
		}
		importMapName, err := functionFileName(functionDir, functionsRoot, importMapPath)
		if err != nil {
			return nil, err
		}
		if !hasBytePlusFile(files, importMapName) {
			if err := appendBytePlusFunctionFile(fsys, &files, filepath.FromSlash(importMapPath), importMapName); err != nil {
				return nil, err
			}
		}
	}
	entrypointPath := path.Join(functionDir, filepath.ToSlash(entrypoint))
	imports := function.ImportMap{}
	if importMap != "" {
		if err := imports.LoadAsDeno(importMapPath, afero.NewIOFS(fsys)); err != nil {
			return nil, errors.Errorf("failed to load function imports: %w", err)
		}
	}
	addDependency := func(filePath string) error {
		filePath = path.Clean(filepath.ToSlash(filePath))
		if path.IsAbs(filePath) {
			return errors.Errorf("function dependency %q is outside %s", filePath, functionsRoot)
		}
		if err := rejectSymlinkPath(fsys, filePath); err != nil {
			return err
		}
		relToRoot, err := slashRel(functionsRoot, filePath)
		if err != nil {
			return err
		}
		if relToRoot == "." || strings.HasPrefix(relToRoot, "../") {
			return errors.Errorf("function dependency %q is outside %s", filePath, functionsRoot)
		}
		name, err := functionFileName(functionDir, functionsRoot, filePath)
		if err != nil {
			return err
		}
		if !hasBytePlusFile(files, name) {
			if err := appendBytePlusFunctionFile(fsys, &files, filepath.FromSlash(filePath), name); err != nil {
				return err
			}
		}
		return nil
	}
	if err := imports.WalkImportPaths(entrypointPath, func(filePath string, w io.Writer) error {
		if err := addDependency(filePath); err != nil {
			return err
		}
		fsPath := filepath.FromSlash(filePath)
		if _, err := fsys.Stat(fsPath); err != nil {
			return err
		}
		file, err := fsys.Open(fsPath)
		if err != nil {
			return errors.Errorf("failed to read function dependency %s: %w", filePath, err)
		}
		defer file.Close()
		if _, err := io.Copy(w, file); err != nil {
			return errors.Errorf("failed to read function dependency %s: %w", filePath, err)
		}
		return nil
	}); err != nil {
		return nil, errors.Errorf("failed to collect function dependencies: %w", err)
	}
	return files, nil
}

func functionFileName(functionDir, functionsRoot, filePath string) (string, error) {
	functionDir = path.Clean(filepath.ToSlash(functionDir))
	functionsRoot = path.Clean(filepath.ToSlash(functionsRoot))
	filePath = path.Clean(filepath.ToSlash(filePath))
	relToRoot, err := slashRel(functionsRoot, filePath)
	if err != nil {
		return "", err
	}
	if relToRoot == "." || strings.HasPrefix(relToRoot, "../") || path.IsAbs(relToRoot) {
		return "", errors.Errorf("function file %q is outside %s", filePath, functionsRoot)
	}
	relToFunction, err := slashRel(functionDir, filePath)
	if err != nil {
		return "", err
	}
	name := relToFunction
	if strings.HasPrefix(name, "../") {
		name = relToRoot
	}
	return name, nil
}

func slashRel(base, target string) (string, error) {
	relative, err := filepath.Rel(filepath.FromSlash(base), filepath.FromSlash(target))
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(relative), nil
}

func rejectSymlinkPath(fsys afero.Fs, filePath string) error {
	lstater, ok := fsys.(afero.Lstater)
	if !ok {
		return nil
	}
	for current := path.Clean(filepath.ToSlash(filePath)); current != "." && current != "/"; current = path.Dir(current) {
		info, _, err := lstater.LstatIfPossible(filepath.FromSlash(current))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return errors.Errorf("failed to inspect function path %s: %w", current, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.Errorf("function path %q contains symlink %q", filePath, current)
		}
	}
	return nil
}

func getBytePlusFunctionSlugs(fsys afero.Fs) ([]string, error) {
	seen := make(map[string]struct{})
	slugs := make([]string, 0)
	entries, err := afero.ReadDir(fsys, utils.FunctionsDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errors.Errorf("failed to read function directory: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() || !utils.FuncSlugPattern.MatchString(entry.Name()) {
			continue
		}
		seen[entry.Name()] = struct{}{}
		slugs = append(slugs, entry.Name())
	}
	for slug := range utils.Config.Functions {
		if _, ok := seen[slug]; ok {
			continue
		}
		seen[slug] = struct{}{}
		slugs = append(slugs, slug)
	}
	return slugs, nil
}

func appendBytePlusFunctionFile(fsys afero.Fs, files *[]gateway.File, filePath, name string) error {
	content, err := afero.ReadFile(fsys, filePath)
	if err != nil {
		return errors.Errorf("failed to read function file %s: %w", filePath, err)
	}
	name = strings.TrimPrefix(filepath.ToSlash(name), "./")
	if name == "" || strings.HasPrefix(name, "../") || path.IsAbs(name) {
		return errors.Errorf("invalid function file path %q", name)
	}
	*files = append(*files, gateway.File{Name: name, Content: string(content)})
	return nil
}

func hasBytePlusFile(files []gateway.File, name string) bool {
	for _, file := range files {
		if file.Name == name {
			return true
		}
	}
	return false
}

func trimFunctionPath(slug, filePath string) string {
	filePath = filepath.ToSlash(filepath.Clean(filePath))
	filePath = strings.TrimPrefix(filePath, "./")
	candidates := []string{
		path.Join(utils.FunctionsDir, slug),
		path.Join("functions", slug),
		path.Join("supabase", "functions", slug),
	}
	if utils.CurrentDirAbs != "" {
		currentDir := filepath.ToSlash(filepath.Clean(utils.CurrentDirAbs))
		candidates = append(candidates,
			path.Join(currentDir, utils.FunctionsDir, slug),
			path.Join(currentDir, "functions", slug),
			path.Join(currentDir, "supabase", "functions", slug),
		)
	}
	for _, candidate := range candidates {
		candidate = filepath.ToSlash(filepath.Clean(candidate))
		if strings.HasPrefix(filePath, candidate+"/") {
			return strings.TrimPrefix(filePath, candidate+"/")
		}
	}
	if idx := strings.LastIndex(filePath, "/functions/"+slug+"/"); idx >= 0 {
		return filePath[idx+len("/functions/"+slug+"/"):]
	}
	return filePath
}

func defaultBytePlusEntrypoint(runtime string) string {
	if strings.HasPrefix(runtime, "native-python") {
		return "app.py"
	}
	return "index.ts"
}

func normalizeBytePlusRuntime(slug, runtime string, fsys afero.Fs) (string, error) {
	configuredRuntime := ""
	if functionConfig, ok := utils.Config.Functions[slug]; ok {
		configuredRuntime = strings.TrimSpace(functionConfig.Runtime)
	}
	if strings.TrimSpace(runtime) == "" || strings.TrimSpace(runtime) == RuntimeAuto {
		runtime = configuredRuntime
	}
	switch strings.TrimSpace(runtime) {
	case "", RuntimeAuto:
		return detectBytePlusRuntime(slug, fsys)
	case RuntimeDeno, "node", "node20", RuntimeNativeNode20:
		return RuntimeNativeNode20, nil
	case "python3.9", "python39", RuntimePython39:
		return RuntimePython39, nil
	case "python3.10", "python310", "python", RuntimePython310:
		return RuntimePython310, nil
	case "python3.12", "python312", RuntimePython312:
		return RuntimePython312, nil
	default:
		return "", errors.Errorf("unsupported runtime %q. Supported values: auto, deno, native-node20/v1, python3.9, python3.10, python3.12", runtime)
	}
}

func detectBytePlusRuntime(slug string, fsys afero.Fs) (string, error) {
	functionDir := filepath.Join(utils.FunctionsDir, slug)
	if exists, err := afero.Exists(fsys, filepath.Join(functionDir, "run.sh")); err != nil {
		return "", errors.Errorf("failed to detect function runtime: %w", err)
	} else if exists {
		return detectBytePlusPythonRuntime(slug), nil
	}
	return RuntimeNativeNode20, nil
}

func detectBytePlusPythonRuntime(slug string) string {
	normalized := strings.ToLower(strings.NewReplacer("_", "-", ".", "-").Replace(slug))
	switch {
	case strings.Contains(normalized, "python-3-9") || strings.Contains(normalized, "python39"):
		return RuntimePython39
	case strings.Contains(normalized, "python-3-10") || strings.Contains(normalized, "python310"):
		return RuntimePython310
	case strings.Contains(normalized, "python-3-12") || strings.Contains(normalized, "python312"):
		return RuntimePython312
	default:
		return RuntimePython312
	}
}
