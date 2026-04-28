package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"devops/internal/normalize"
)

func newStateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "state <id> <state>",
		Short: "Change work item state",
		Long: `Change work item state.

Arguments:
  id      Work item ID
  state   New state (e.g., active, in-progress, resolved, closed)
          Use 'fields states <type>' to discover valid states

Examples:
  state 42 active
  state 42 in-progress
  state 42 "Ready for Dev"`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			state := normalize.StateName(args[1])
			result, err := svc.SetWorkItemState(id, state)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}
