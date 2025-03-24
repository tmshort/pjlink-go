// Copyright © 2025 Todd Short <todd.short@me.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package commands

import (
	"github.com/spf13/cobra"
)

func init() {
	// statusCmd represents the status command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "writeconfig",
		Short: "Write configuration file",
		Run:   writeconfig,
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Display status of Projector",
		Run:   status,
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "power <on|off>",
		Short: "Power projector on or off",
		Run:   power,
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "input <name>",
		Short: "Select the projector input",
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "inputs",
		Short: "List the projector inputs",
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "mute <audio|video|all>",
		Short: "Mute the projector audio or video",
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "umute <audio|video|all>",
		Short: "Unmute the projector audio or video",
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "info",
		Short: "Provide projector information",
		Run:   info,
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "lamps",
		Short: "List projector lamps",
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "errors",
		Short: "List projector errors",
	})

}
