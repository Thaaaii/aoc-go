package command

import (
	"fmt"
	"time"

	"github.com/Thaaaii/aoc-go/pkg/cli/chooser"
	"github.com/spf13/cobra"
)

type RunCommand struct {
	yearChooser *chooser.Year
	config      flags
}

type flags struct {
	year int
	day  int
}

func NewRunCommand(yearChooser *chooser.Year) *cobra.Command {
	runCommand := RunCommand{
		yearChooser: yearChooser,
	}
	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Command runs the code.",
		Long:  "Command runs the code for the specified year and day and prints it to the console.",
		RunE:  runCommand.run,
	}

	runCmd.Flags().IntVar(&runCommand.config.year, "year", 2015, "Selects the year of the advent of code challenge.")
	runCmd.Flags().IntVar(&runCommand.config.day, "day", 1, "Selects the day of the selected year.")

	return runCmd
}

func (c *RunCommand) run(cmd *cobra.Command, args []string) error {
	days, err := c.yearChooser.GetDaysForYear(c.config.year)
	if err != nil {
		return err
	}

	now := time.Now()
	result, err := days.GetSolution(c.config.day)
	if err != nil {
		return err
	}

	fmt.Println("Execution time: ", time.Since(now))
	fmt.Println(result)

	return nil
}
