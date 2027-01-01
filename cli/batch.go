package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/go-kanna/internal/deps"
	"github.com/go-kanna/internal/packages"
)

// Batch does the runs in holds, as deps.BatchFlag says, and writes their outcomes to env.Out. The code it returns
// tells only whether it could: that of each run is in its outcome.
func (c Command[C]) Batch(env Env, in io.Reader) int {
	var runs []deps.Run
	if err := json.NewDecoder(in).Decode(&runs); err != nil {
		fmt.Fprintf(env.Err, "%s: read the runs of %s: %v\n", c.Name, deps.BatchFlag, err)
		return ExitUsage
	}

	dirs := make([]string, len(runs))
	for i, r := range runs {
		dirs[i] = r.Dir
	}
	defer packages.Together(dirs)()

	outcomes := make([]deps.Outcome, len(runs))
	for i, r := range runs {
		var stdout, stderr strings.Builder
		code := c.exec(Env{Out: &stdout, Err: &stderr, Dir: r.Dir, Getenv: env.Getenv}, r.Args, true)
		outcomes[i] = deps.Outcome{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}
	}
	if err := json.NewEncoder(env.Out).Encode(outcomes); err != nil {
		fmt.Fprintf(env.Err, "%s: %v\n", c.Name, err)
		return ExitFailure
	}
	return ExitOK
}
