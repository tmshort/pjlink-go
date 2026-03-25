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
	"fmt"
	"os"

	"github.com/tmshort/pjlink-go/pkg/pjlink"

	"github.com/spf13/cobra"
)

func power(cmd *cobra.Command, args []string) {
	proj := createProjector()

	if len(args) == 1 {
		if args[0] != pjlink.ON && args[0] != pjlink.OFF {
			fmt.Fprintln(os.Stderr, "unknown argument", args[0])
			os.Exit(1)
		}

		if args[0] == pjlink.ON {
			err := proj.PowerOn()
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
			}
		}

		if args[0] == pjlink.OFF {
			err := proj.PowerOff()
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
			}
		}
	} else if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "unknown argument", args[0])
	}

	stat, err := proj.Power()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
	} else {
		printResponse(stat)
	}
}
