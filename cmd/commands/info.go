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

	"github.com/spf13/cobra"

	"github.com/tmshort/pjlink-go/pkg/pjlink"
)

func info(cmd *cobra.Command, args []string) {
	proj := createProjector()
	info := args

	if len(args) == 0 || (len(args) == 1 && args[0] == "all") {
		info = []string{"name", "manufacturer", "model", "version"}
	}

	for _, i := range info {
		p, ok := pjlink.HumanToRawCommands[i]
		if !ok {
			fmt.Fprintln(os.Stderr, "unknown property", i)
			os.Exit(1)
		}
		s, err := proj.GetProperty(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error retreiving property: %s: %v\n", i, err)
			os.Exit(1)
		}
		fmt.Println(i, s)
	}
}
