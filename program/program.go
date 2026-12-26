// Package program describes the program yup-cut, which prints the selected parts of each line.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-cut"
)

const synopsis = `cut OPTION... [FILE...]

Print the selected parts of each line of each FILE.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "cut",
		Summary:  "remove sections from each line of files",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Cut),
		Flags: []cli.Flag[command.Settings]{
			cli.Text[command.CutDelimiter]("delimiter", "d", "use DELIM instead of TAB for field delimiter"),
			cli.Text[command.CutFields]("fields", "f", "select only these fields (e.g. 1,3-5,7-)"),
			cli.Text[command.CutChars]("characters", "c", "select only these characters (e.g. 1-3,5)"),
			cli.Text[command.CutBytes]("bytes", "b", "select only these bytes (e.g. 1-3,5)"),
			cli.Bool(
				"complement",
				"",
				"complement the set of selected bytes, characters or fields",
				command.CutComplement,
			),
		},
	}
}
