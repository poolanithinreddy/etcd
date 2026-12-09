// Copyright 2026 The etcd Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package command

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"go.etcd.io/etcd/pkg/v3/cobrautl"
)

func TestPutRejectsExtraArgument(t *testing.T) {
	// Argument validation exits the process rather than returning an error.
	const child = "ETCD_TEST_PUT_EXTRA_ARGUMENT"
	if os.Getenv(child) == "1" {
		NewPutCommand()
		getPutOp([]string{"key", "value", "extra"})
		return
	}

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestPutRejectsExtraArgument$")
	cmd.Env = append(os.Environ(), child+"=1")
	output, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, "%s", output)
	require.Equal(t, cobrautl.ExitBadArgs, exitErr.ExitCode(), "%s", output)
	require.Contains(t, string(output), "put command needs")
}
