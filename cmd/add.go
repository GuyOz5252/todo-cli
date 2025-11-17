package cmd

import (
	"fmt"
	"strings"

	"github.com/GuyOz5252/todo-cli/todo"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

func addCommand(repo todo.Repository) *cobra.Command {
	return &cobra.Command{
		Use:   "add <title>",
		Short: "Add a todo",
		Long:  `Adds a new todo item`,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t := todo.Todo{
				ID:    uuid.NewString(),
				Title: strings.Join(args, " "),
			}

			if err := repo.Add(cmd.Context(), t); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Added todo: %s\n", t.Title)
			return nil
		},
	}
}
