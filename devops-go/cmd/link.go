package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newLinkCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "link <parentId> <childId>",
		Short: "Link a parent work item to a child (hierarchy)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			parentId, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid parentId: %s", args[0])
			}
			childId, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid childId: %s", args[1])
			}
			result, err := svc.LinkParentChild(parentId, childId)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newChildrenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "children <parentId>",
		Short: "Get child work items of a parent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.GetChildWorkItems(id)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}
