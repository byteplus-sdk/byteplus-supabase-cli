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

// Copyright (c) 2021 Supabase, Inc. and contributors
//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

package cmd

import (
	"fmt"
	"os"
	"time"

	phtelemetry "github.com/byteplus-sdk/byteplus-supabase-cli/internal/telemetry"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var telemetryCmd = &cobra.Command{
	GroupID: groupLocalDev,
	Use:     "telemetry",
	Short:   "Manage CLI telemetry settings",
}

var telemetryEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable CLI telemetry",
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := phtelemetry.SetEnabled(afero.NewOsFs(), true, time.Now()); err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, "Telemetry is enabled.")
		return nil
	},
}

var telemetryDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable CLI telemetry",
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := phtelemetry.SetEnabled(afero.NewOsFs(), false, time.Now()); err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, "Telemetry is disabled.")
		return nil
	},
}

var telemetryStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show CLI telemetry status",
	RunE: func(cmd *cobra.Command, args []string) error {
		state, _, err := phtelemetry.Status(afero.NewOsFs(), time.Now())
		if err != nil {
			return err
		}
		status := "disabled"
		if state.Enabled {
			status = "enabled"
		}
		fmt.Fprintf(os.Stdout, "Telemetry is %s.\n", status)
		return nil
	},
}

func registerTelemetryCommands() {
	telemetryCmd.AddCommand(telemetryEnableCmd)
	telemetryCmd.AddCommand(telemetryDisableCmd)
	telemetryCmd.AddCommand(telemetryStatusCmd)
	// rootCmd.AddCommand(telemetryCmd) // BytePlus has not integrated a CLI telemetry backend yet; not exposed at this stage
}
