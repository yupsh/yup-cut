package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"tab": "a\tb\tc\n",
	}, []clitest.Case{
		{Args: []string{"-d ", "-f2", "one"}, Stdin: stdin, Stdout: "2\n10\n10\n1\n"},
		{Args: []string{"-c1", "one"}, Stdin: stdin, Stdout: "b\na\na\nC\n"},
		{Args: []string{"-b", "3-", "one"}, Stdin: stdin, Stdout: "2\n10\n10\n1\n"},
		{Args: []string{"--complement", "-f", "2", "tab"}, Stdin: stdin, Stdout: "a\tc\n"},
		{Args: []string{"-f", "x", "one"}, Stdin: stdin, Stderr: "invalid list", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
