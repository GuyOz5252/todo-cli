package cmd

import (
	"os"

	"github.com/GuyOz5252/todo-cli/todo"
	"github.com/spf13/cobra"
)

func Execute(repository todo.Repository) {
	if err := rootCommand(repository).Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCommand(repo todo.Repository) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "todo-cli",
		Short: "todo-cli tool",
		Long:  `A CLI utility for managing todo items.`,
	}

	rootCmd.AddCommand(addCommand(repo))
	rootCmd.AddCommand(completeCommand(repo))
	return rootCmd
}
