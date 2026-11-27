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

package flags

import (
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
)

func LoadConfig(fsys afero.Fs) error {
	utils.Config.ProjectId = Target.ProjectID
	if err := utils.Config.Load("", utils.NewRootFS(fsys)); err != nil {
		return err
	}
	utils.UpdateDockerIds()
	// Apply profile specific overrides
	if strings.EqualFold(utils.CurrentProfile.Name, "snap") {
		ext := utils.Config.Auth.External["snapchat"]
		ext.Enabled = true
		ext.ClientId = utils.CurrentProfile.AuthClientID
		// Any dummy value should work for local dev
		ext.Secret.Value = utils.CurrentProfile.AuthClientID
		utils.Config.Auth.External["snapchat"] = ext
	}
	return nil
}

func LoadConfigForWorkspace(fsys afero.Fs, workspaceID string) error {
	utils.Config.ProjectId = workspaceID
	if err := utils.Config.Load("", utils.NewRootFS(fsys)); err != nil {
		return err
	}
	utils.UpdateDockerIds()
	return nil
}
