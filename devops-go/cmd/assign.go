package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newAssignCmd() *cobra.Command {
	var user string

	c := &cobra.Command{
		Use:   "assign <id>",
		Short: "Assign a work item to a user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if user == "" {
				return fmt.Errorf("--user is required")
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.AssignWorkItem(id, user)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().StringVar(&user, "user", "", "User name or email to assign to (required)")
	return c
}

func newUnassignCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unassign <id>",
		Short: "Remove assignment from a work item",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.UnassignWorkItem(id)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}
