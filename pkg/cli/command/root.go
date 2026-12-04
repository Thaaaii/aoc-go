package command

import (
	aoc2026 "github.com/Thaaaii/aoc-go/aoc/2026"
	"github.com/Thaaaii/aoc-go/pkg/cli/chooser"
	"github.com/Thaaaii/aoc-go/pkg/solution"
	"github.com/spf13/cobra"
)

func NewRootCommand(cmds ...*cobra.Command) *cobra.Command {
	aocCommand := &cobra.Command{
		Use:   "aoc",
		Short: "CLI tool for AOC to set up files for coding, run code and submit results.",
		Long: `Helpful CLI tool for the yearly advent of code challenges.

		It helps automating most of the workflow for advent of code like getting the task and input files, running and printing the solutions
		and also submitting the results to the site.
		`,
	}

	aocCommand.AddCommand(cmds...)

	return aocCommand
}

func InitCli() *cobra.Command {
	years := []solution.Days{
		aoc2026.NewChooser(),
	}

	yearChooser := chooser.NewYearChooser(years...)
	runCmd := NewRunCommand(yearChooser)
	rootCmd := NewRootCommand(runCmd)

	return rootCmd
}
