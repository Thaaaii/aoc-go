package main

import (
	"log"
	"os"

	"github.com/Thaaaii/aoc-go/pkg/cli/command"
)

func main() {
	rootCmd := command.InitCli()
	if err := rootCmd.Execute(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
