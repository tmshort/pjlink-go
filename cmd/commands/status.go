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
)

func status(cmd *cobra.Command, args []string) {
	fmt.Fprintf(os.Stderr, "Status of projector... \n")

	stat, err := createProjector().GetPowerStatus()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s", err.Error())
	} else {
		printResponse(stat)
	}
}
