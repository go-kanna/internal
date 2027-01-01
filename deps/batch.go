package deps

// BatchFlag asks a generator to do the runs it reads from its standard input, a JSON array of Run, and to answer with
// an array of Outcome in the same order. They share what they load, so none of them may write: each has to ask for
// -deps or -check.
//
// A generator from before it refuses the flag, as it does any it does not know, and is then run once for each.
const BatchFlag = "-batch"

type Run struct {
	Dir  string   `json:"dir"` // an absolute path
	Args []string `json:"args"`
}

type Outcome struct {
	Code   int    `json:"code"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}
