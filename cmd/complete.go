package cmd

import (
	"fmt"

	"github.com/GuyOz5252/todo-cli/todo"
	"github.com/spf13/cobra"
)

func completeCommand(repo todo.Repository) *cobra.Command {
	return &cobra.Command{
		Use: "complete <todo-id>",
		Short: "Complete a todo",
		Long: "Completes a todo item",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t := todo.Todo{}
			repo.Complete(cmd.Context(), args[0])
			fmt.Fprintf(cmd.OutOrStdout(), "Completed todo: %s\n", t.Title)

			return nil
		},
	}
}
